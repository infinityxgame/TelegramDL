package downloader

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gotd/td/tg"

	"tgdown/pkg/storage"
	"tgdown/pkg/telegram"
)

// Un teclado inline puede mezclar botones callback con URL o WebApp: solo los
// callback son pulsables desde aquí, sin mirar el texto de la etiqueta.
func TestExtractCallbackButtonsOnlyCallbacks(t *testing.T) {
	msg := &tg.Message{
		ReplyMarkup: &tg.ReplyInlineMarkup{
			Rows: []tg.KeyboardButtonRow{
				{
					Buttons: []tg.KeyboardButtonClass{
						&tg.KeyboardButtonURL{Text: "Canal", URL: "https://example.com"},
						&tg.KeyboardButtonCallback{Text: "Desbloquear Programa", Data: []byte("unlock:1")},
					},
				},
				{
					Buttons: []tg.KeyboardButtonClass{
						&tg.KeyboardButtonWebView{Text: "Abrir", URL: "https://example.com"},
						&tg.KeyboardButtonCallback{Text: "Con clave", Data: []byte("unlock:2"), RequiresPassword: true},
					},
				},
			},
		},
	}

	buttons := ExtractCallbackButtons(msg)
	if len(buttons) != 2 {
		t.Fatalf("se esperaban 2 botones callback, got %d", len(buttons))
	}
	if buttons[0].Row != 0 || buttons[0].Column != 1 || buttons[0].Text != "Desbloquear Programa" || string(buttons[0].Data) != "unlock:1" || buttons[0].RequiresPassword {
		t.Fatalf("primer botón inesperado: %+v", buttons[0])
	}
	if buttons[1].Row != 1 || buttons[1].Column != 1 || !buttons[1].RequiresPassword || string(buttons[1].Data) != "unlock:2" {
		t.Fatalf("segundo botón inesperado: %+v", buttons[1])
	}

	labels := CallbackButtonLabels(msg)
	if len(labels) != 2 || labels[0] != "Desbloquear Programa" || labels[1] != "Con clave" {
		t.Fatalf("etiquetas inesperadas: %v", labels)
	}

	if got := ExtractCallbackButtons(nil); got != nil {
		t.Fatalf("mensaje nil no debe tener botones: %v", got)
	}
	if got := ExtractCallbackButtons(&tg.Message{ReplyMarkup: &tg.ReplyKeyboardMarkup{}}); got != nil {
		t.Fatalf("teclado no inline no debe tener botones callback: %v", got)
	}
}

func ephemeralVideo(id int, fileName string) *tg.EphemeralMessage {
	return &tg.EphemeralMessage{
		ID:      id,
		PeerID:  &tg.PeerChannel{ChannelID: 123},
		Date:    1700000000,
		Message: "Listo",
		Media: &tg.MessageMediaDocument{
			Document: &tg.Document{
				MimeType: "video/mp4",
				Size:     2048,
				Attributes: []tg.DocumentAttributeClass{
					&tg.DocumentAttributeFilename{FileName: fileName},
				},
			},
		},
	}
}

// Los efímeros se convierten en descargas con prefijo callback y solo si
// traen multimedia descargable; el mensaje debe quedar cacheado para el motor.
func TestBuildCallbackDownloads(t *testing.T) {
	media := ephemeralVideo(77, "desbloqueado.mp4")
	textOnly := &tg.EphemeralMessage{ID: 78, Message: "Solo texto"}

	pending, firstText := buildCallbackDownloads(-100123, "scanner", []*tg.EphemeralMessage{nil, media, textOnly})
	if len(pending) != 1 {
		t.Fatalf("se esperaba 1 descarga, got %d", len(pending))
	}
	entry := pending[0]
	wantID := fmt.Sprintf("%s%d:%d", storage.CallbackEphemeralItemIDPrefix, int64(-100123), 77)
	if entry.item.ID != wantID {
		t.Fatalf("ID = %q, want %q", entry.item.ID, wantID)
	}
	if !entry.item.IsEphemeral() {
		t.Fatalf("el elemento debe marcarse como efímero: %+v", entry.item)
	}
	if entry.item.FileName != "desbloqueado.mp4" || entry.item.ChatID != -100123 || entry.item.MessageID != 77 || entry.item.Source != "scanner" {
		t.Fatalf("elemento inesperado: %+v", entry.item)
	}
	if entry.item.Kind != string(KindVideo) || entry.item.TotalBytes != 2048 {
		t.Fatalf("multimedia mal extraída: %+v", entry.item)
	}
	if entry.message == nil || entry.message.ID != 77 {
		t.Fatalf("el mensaje efímero debe adjuntarse para la caché: %+v", entry.message)
	}
	if firstText != "Listo" {
		t.Fatalf("texto del bot = %q, want Listo", firstText)
	}
}

func TestWaitForCallbackEphemeralTimeout(t *testing.T) {
	origFirst, origQuiet, origCollect := callbackFirstUpdateTimeout, callbackQuietPeriod, callbackCollectWindow
	callbackFirstUpdateTimeout = 60 * time.Millisecond
	callbackQuietPeriod = 20 * time.Millisecond
	callbackCollectWindow = 200 * time.Millisecond
	t.Cleanup(func() {
		callbackFirstUpdateTimeout, callbackQuietPeriod, callbackCollectWindow = origFirst, origQuiet, origCollect
	})

	updates := make(chan telegram.EphemeralUpdate, 2)
	_, err := waitForCallbackEphemeral(context.Background(), updates, "espera del bot")
	if !errors.Is(err, ErrCallbackTimeout) {
		t.Fatalf("se esperaba ErrCallbackTimeout, got %v", err)
	}
	if !strings.Contains(err.Error(), "espera del bot") {
		t.Fatalf("el error debe incluir el texto del bot: %v", err)
	}
}

// Varios efímeros encadenados se recogen hasta el silencio breve y las
// ediciones del mismo ID actualizan el mensaje en lugar de duplicarlo.
func TestWaitForCallbackEphemeralCollectsAndDedupes(t *testing.T) {
	origFirst, origQuiet, origCollect := callbackFirstUpdateTimeout, callbackQuietPeriod, callbackCollectWindow
	callbackFirstUpdateTimeout = 500 * time.Millisecond
	callbackQuietPeriod = 30 * time.Millisecond
	callbackCollectWindow = 400 * time.Millisecond
	t.Cleanup(func() {
		callbackFirstUpdateTimeout, callbackQuietPeriod, callbackCollectWindow = origFirst, origQuiet, origCollect
	})

	updates := make(chan telegram.EphemeralUpdate, 4)
	go func() {
		time.Sleep(10 * time.Millisecond)
		updates <- telegram.EphemeralUpdate{Message: &tg.EphemeralMessage{ID: 10, Message: "primero"}}
		time.Sleep(10 * time.Millisecond)
		updates <- telegram.EphemeralUpdate{Message: &tg.EphemeralMessage{ID: 10, Message: "editado"}}
		time.Sleep(10 * time.Millisecond)
		updates <- telegram.EphemeralUpdate{Message: &tg.EphemeralMessage{ID: 11, Message: "segundo"}}
	}()

	got, err := waitForCallbackEphemeral(context.Background(), updates, "")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("se esperaban 2 mensajes deduplicados, got %d", len(got))
	}
	if got[0].ID != 10 || got[0].Message != "editado" {
		t.Fatalf("el primer mensaje debe reflejar la edición: %+v", got[0])
	}
	if got[1].ID != 11 || got[1].Message != "segundo" {
		t.Fatalf("segundo mensaje inesperado: %+v", got[1])
	}
}

func TestWaitForCallbackEphemeralHonorsContext(t *testing.T) {
	origFirst, origQuiet, origCollect := callbackFirstUpdateTimeout, callbackQuietPeriod, callbackCollectWindow
	callbackFirstUpdateTimeout = time.Second
	callbackQuietPeriod = 20 * time.Millisecond
	callbackCollectWindow = time.Second
	t.Cleanup(func() {
		callbackFirstUpdateTimeout, callbackQuietPeriod, callbackCollectWindow = origFirst, origQuiet, origCollect
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	updates := make(chan telegram.EphemeralUpdate, 1)
	_, err := waitForCallbackEphemeral(ctx, updates, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("se esperaba context.Canceled, got %v", err)
	}
}
