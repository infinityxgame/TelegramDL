package downloader

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"tgdown/pkg/config"
	"tgdown/pkg/i18n"
	"tgdown/pkg/logbus"
	"tgdown/pkg/storage"
	"tgdown/pkg/telegram"
)

// Errores centinela de la pulsación de botones inline. Los textos que ve el
// usuario salen de i18n; estos valores permiten reaccionar en el servidor o en
// las pruebas sin depender de la redacción.
var (
	ErrQueueFull           = errors.New("download queue is full")
	ErrNoCallbackButtons   = errors.New("message has no callback buttons")
	ErrCallbackUnsupported = errors.New("callback button is not supported")
	ErrCallbackTimeout     = errors.New("callback response timed out")
	ErrCallbackRejected    = errors.New("callback was rejected")
	ErrCallbackNoMedia     = errors.New("callback response has no downloadable media")
)

// callbackError lleva el error centinela y el texto ya traducido para la UI.
type callbackError struct {
	kind error
	msg  string
}

func (e *callbackError) Error() string { return e.msg }
func (e *callbackError) Unwrap() error { return e.kind }

func newCallbackError(kind error, msg string) error {
	return &callbackError{kind: kind, msg: msg}
}

// Tiempos de espera de la respuesta efímera. Son variables para poder acotarlos
// en las pruebas sin tocar el comportamiento real.
var (
	callbackFirstUpdateTimeout = 20 * time.Second
	callbackQuietPeriod        = 900 * time.Millisecond
	callbackCollectWindow      = 6 * time.Second
)

// InlineCallbackButton es un botón callback de un teclado inline. Solo se
// recorre el tipo callback; los botones URL, WebApp o juego no entran aquí.
type InlineCallbackButton struct {
	Row              int
	Column           int
	Text             string
	Data             []byte
	RequiresPassword bool
}

// ExtractCallbackButtons recorre el ReplyInlineMarkup del mensaje y devuelve
// únicamente los botones callback. No se mira el texto del botón para decidir:
// cualquier teclado inline con KeyboardButtonCallback vale.
func ExtractCallbackButtons(msg *tg.Message) []InlineCallbackButton {
	if msg == nil {
		return nil
	}
	markup, ok := msg.ReplyMarkup.(*tg.ReplyInlineMarkup)
	if !ok || markup == nil {
		return nil
	}
	var buttons []InlineCallbackButton
	for rowIdx := range markup.Rows {
		row := &markup.Rows[rowIdx]
		for colIdx := range row.Buttons {
			callback, isCallback := row.Buttons[colIdx].(*tg.KeyboardButtonCallback)
			if !isCallback || callback == nil {
				continue
			}
			buttons = append(buttons, InlineCallbackButton{
				Row:              rowIdx,
				Column:           colIdx,
				Text:             callback.Text,
				Data:             callback.Data,
				RequiresPassword: callback.RequiresPassword,
			})
		}
	}
	return buttons
}

// CallbackButtonLabels devuelve las etiquetas de los botones callback en su
// orden. Solo es metadato para mostrar en el panel; nunca decide qué pulsar.
func CallbackButtonLabels(msg *tg.Message) []string {
	buttons := ExtractCallbackButtons(msg)
	if len(buttons) == 0 {
		return nil
	}
	labels := make([]string, len(buttons))
	for i := range buttons {
		labels[i] = buttons[i].Text
	}
	return labels
}

// CallbackPressResult resume la pulsación de un botón inline y los archivos
// efímeros que ha dejado en la cola de descargas.
type CallbackPressResult struct {
	AnswerMessage string                 `json:"answer_message,omitempty"`
	AnswerURL     string                 `json:"answer_url,omitempty"`
	AnswerAlert   bool                   `json:"answer_alert,omitempty"`
	Queued        int                    `json:"queued"`
	Items         []storage.DownloadItem `json:"items,omitempty"`
}

type pendingEphemeralDownload struct {
	item    storage.DownloadItem
	message *tg.Message
}

// PressInlineCallback pulsa un botón callback del mensaje indicado desde la
// sesión MTProto de tgdown, captura los mensajes efímeros que Telegram envía
// como respuesta y encola su multimedia. Telegram solo manda esos efímeros a
// la sesión que pulsó, así que la pulsación tiene que salir de aquí.
func (e *Engine) PressInlineCallback(ctx context.Context, chatID int64, msgID int, buttonIndex int, source string) (*CallbackPressResult, error) {
	if e == nil || e.clientMgr == nil {
		return nil, errors.New(i18n.T("callback.clientUnavailable"))
	}
	if err := e.clientMgr.WaitReady(ctx); err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("callback.clientNotReady"), err)
	}
	raw := e.clientMgr.RawClient()
	if raw == nil {
		return nil, errors.New(i18n.T("callback.clientNotReady"))
	}

	e.callbackMu.Lock()
	defer e.callbackMu.Unlock()

	msg, err := e.fetchMessage(ctx, chatID, msgID)
	if err != nil {
		failure := i18n.T("callback.sourceFetchFailed", msgID, chatID, err)
		log.Printf("[CALLBACK] %s", failure)
		return nil, fmt.Errorf("%s: %w", failure, err)
	}

	buttons := ExtractCallbackButtons(msg)
	if len(buttons) == 0 {
		return nil, newCallbackError(ErrNoCallbackButtons, i18n.T("callback.noButtons", msgID))
	}
	if buttonIndex < 0 || buttonIndex >= len(buttons) {
		return nil, newCallbackError(ErrNoCallbackButtons, i18n.T("callback.invalidButton", buttonIndex, msgID))
	}
	button := buttons[buttonIndex]
	if button.RequiresPassword {
		return nil, newCallbackError(ErrCallbackUnsupported, i18n.T("callback.passwordButton"))
	}

	peer, err := e.getInputPeer(ctx, chatID)
	if err != nil {
		failure := i18n.T("callback.peerFailed", chatID, err)
		log.Printf("[CALLBACK] %s", failure)
		return nil, fmt.Errorf("%s: %w", failure, err)
	}

	// La suscripción se registra antes de invocar la API: el update efímero
	// puede llegar mientras la petición aún espera la respuesta del bot.
	updates, cancelWait := e.clientMgr.SubscribeEphemeralUpdates()
	defer cancelWait()

	request := &tg.MessagesGetBotCallbackAnswerRequest{
		Peer:  peer,
		MsgID: msgID,
	}
	request.SetData(button.Data)

	logbus.Info(logbus.CatDownloads, i18n.T("callback.pressStarted", msgID, chatID), "")
	answer, err := raw.MessagesGetBotCallbackAnswer(ctx, request)
	if err != nil {
		return nil, classifyCallbackRPCError(err, chatID, msgID)
	}

	result := &CallbackPressResult{}
	botMessage := ""
	if answer != nil {
		result.AnswerMessage = answer.Message
		result.AnswerURL = answer.URL
		result.AnswerAlert = answer.Alert
		botMessage = strings.TrimSpace(answer.Message)
		if answer.Alert && botMessage != "" {
			logbus.Warn(logbus.CatDownloads, i18n.T("callback.rejectedByBot", botMessage), "")
			return nil, newCallbackError(ErrCallbackRejected, i18n.T("callback.rejectedByBot", botMessage))
		}
		if answer.HasURL || strings.TrimSpace(answer.URL) != "" {
			logbus.Warn(logbus.CatDownloads, i18n.T("callback.answerURL"), answer.URL)
			return nil, newCallbackError(ErrCallbackUnsupported, i18n.T("callback.answerURL"))
		}
	}

	ephemeralMessages, waitErr := waitForCallbackEphemeral(ctx, updates, botMessage)
	if waitErr != nil {
		log.Printf("[CALLBACK] %s", i18n.T("callback.waitErrorLog", msgID, chatID, waitErr))
		return nil, waitErr
	}

	if source == "" {
		source = "manual"
	}
	pending, ephemeralText := buildCallbackDownloads(chatID, source, ephemeralMessages)
	if len(pending) == 0 {
		detail := botMessage
		if detail == "" {
			detail = ephemeralText
		}
		if detail != "" {
			logbus.Warn(logbus.CatDownloads, i18n.T("callback.noMediaWithDetail", detail), "")
			return nil, newCallbackError(ErrCallbackNoMedia, i18n.T("callback.noMediaWithBotText", detail))
		}
		logbus.Warn(logbus.CatDownloads, i18n.T("callback.noMedia"), "")
		return nil, newCallbackError(ErrCallbackNoMedia, i18n.T("callback.noMedia"))
	}

	queued := 0
	for _, entry := range pending {
		// El mensaje efímero se guarda antes de encolarlo: Telegram no lo
		// devuelve si se pide después por ID.
		e.CacheMessage(entry.item.ID, entry.message)
		if e.QueueItem(entry.item) == "" {
			e.mu.Lock()
			delete(e.messageCache, entry.item.ID)
			e.mu.Unlock()
			log.Printf("[CALLBACK] %s", i18n.T("callback.queueRejectedLog", entry.item.ID))
			if queued == 0 {
				return nil, newCallbackError(ErrQueueFull, i18n.T("callback.queueRejected"))
			}
			continue
		}
		result.Items = append(result.Items, entry.item)
		queued++
	}

	result.Queued = queued
	logbus.Info(logbus.CatDownloads, i18n.T("callback.queued", queued), "")
	return result, nil
}

func classifyCallbackRPCError(err error, chatID int64, msgID int) error {
	switch {
	case tgerr.Is(err, "BOT_RESPONSE_TIMEOUT"):
		log.Printf("[CALLBACK] %s", i18n.T("callback.botTimeoutLog", msgID, chatID, err))
		return newCallbackError(ErrCallbackTimeout, i18n.T("callback.botTimeout"))
	case tgerr.Is(err, "PASSWORD_MISSING", "SESSION_PASSWORD_NEEDED"):
		return newCallbackError(ErrCallbackUnsupported, i18n.T("callback.passwordButton"))
	default:
		log.Printf("[CALLBACK] %s", i18n.T("callback.pressFailed", msgID, chatID, err))
		return newCallbackError(ErrCallbackRejected, i18n.T("callback.rejected", err))
	}
}

// waitForCallbackEphemeral espera el primer mensaje efímero y luego recoge los
// que lleguen encadenados hasta que pase un silencio breve o se agote la
// ventana total. Las ediciones del mismo ID actualizan el mensaje ya recibido.
func waitForCallbackEphemeral(ctx context.Context, updates <-chan telegram.EphemeralUpdate, botMessage string) ([]*tg.EphemeralMessage, error) {
	firstTimer := time.NewTimer(callbackFirstUpdateTimeout)
	defer firstTimer.Stop()
	firstC := firstTimer.C

	var quietTimer *time.Timer
	var quietC <-chan time.Time
	var totalTimer *time.Timer
	var totalC <-chan time.Time
	defer func() {
		if quietTimer != nil {
			quietTimer.Stop()
		}
		if totalTimer != nil {
			totalTimer.Stop()
		}
	}()

	resetQuiet := func() {
		if quietTimer == nil {
			quietTimer = time.NewTimer(callbackQuietPeriod)
			quietC = quietTimer.C
			return
		}
		if !quietTimer.Stop() {
			select {
			case <-quietTimer.C:
			default:
			}
		}
		quietTimer.Reset(callbackQuietPeriod)
	}

	var messages []*tg.EphemeralMessage
	seen := make(map[int]int)

	for {
		select {
		case <-ctx.Done():
			return messages, ctx.Err()
		case <-firstC:
			if botMessage != "" {
				return nil, newCallbackError(ErrCallbackTimeout, i18n.T("callback.waitTimeout", botMessage))
			}
			return nil, newCallbackError(ErrCallbackTimeout, i18n.T("callback.waitTimeoutNoAnswer"))
		case update := <-updates:
			if update.Message == nil {
				continue
			}
			if idx, exists := seen[update.Message.ID]; exists {
				messages[idx] = update.Message
				continue
			}
			seen[update.Message.ID] = len(messages)
			messages = append(messages, update.Message)
			firstC = nil
			resetQuiet()
			if totalTimer == nil {
				totalTimer = time.NewTimer(callbackCollectWindow)
				totalC = totalTimer.C
			}
		case <-quietC:
			return messages, nil
		case <-totalC:
			return messages, nil
		}
	}
}

// buildCallbackDownloads convierte los efímeros capturados en descargas
// listas para encolar, con su mensaje ya adaptado para la caché del motor.
func buildCallbackDownloads(chatID int64, source string, messages []*tg.EphemeralMessage) ([]pendingEphemeralDownload, string) {
	var pending []pendingEphemeralDownload
	firstText := ""
	now := float64(time.Now().UnixNano()) / 1e9

	for _, ephemeral := range messages {
		if ephemeral == nil {
			continue
		}
		msg := MessageFromEphemeral(ephemeral)
		if msg == nil {
			continue
		}
		if firstText == "" {
			if trimmed := strings.TrimSpace(msg.Message); trimmed != "" {
				firstText = truncateRunes(trimmed, 160)
			}
		}
		media := ExtractMediaInfo(msg)
		if media == nil {
			continue
		}
		itemID := fmt.Sprintf("%s%d:%d", storage.CallbackEphemeralItemIDPrefix, chatID, ephemeral.ID)
		item := storage.DownloadItem{
			ID:               itemID,
			JobID:            fmt.Sprintf("callback:%d", chatID),
			MessageID:        int64(msg.ID),
			ChatID:           chatID,
			FileName:         media.FileName,
			CaptionFileName:  media.CaptionFileName,
			OriginalFileName: media.OriginalFileName,
			Status:           "queued",
			Kind:             string(media.Kind),
			TotalStr:         config.FormatBytes(float64(media.FileSize)),
			TotalBytes:       media.FileSize,
			Source:           source,
			CreatedAt:        now + float64(len(pending))*0.0001,
			UpdatedAt:        now,
		}
		pending = append(pending, pendingEphemeralDownload{item: item, message: msg})
	}
	return pending, firstText
}
