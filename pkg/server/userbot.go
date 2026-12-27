package server

import (
	"context"
	"fmt"
	"html"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"tgdown/pkg/config"
	"tgdown/pkg/downloader"
	"tgdown/pkg/storage"
	"tgdown/pkg/userbot"
)

// handleUserbotMessage procesa exclusivamente comandos escritos por el dueño
// de la cuenta. El callback está separado del listener y del Bot API.
func (s *Server) handleUserbotMessage(ctx context.Context, _ tg.Entities, msg *tg.Message) error {
	if msg == nil || !msg.Out || msg.EditDate != 0 || s.downloader == nil || s.clientMgr == nil {
		return nil
	}
	if _, forwarded := msg.GetFwdFrom(); forwarded {
		return nil
	}
	s.mu.RLock()
	enabled := s.config.UserbotEnabled
	s.mu.RUnlock()
	if !enabled {
		return nil
	}
	command, ok := userbot.ParseCommand(msg.Message)
	if !ok {
		return nil
	}

	chatID, ok := userbotChatID(msg.PeerID)
	if !ok {
		return nil
	}

	replyTo := 0
	if msg.ReplyTo != nil {
		if header, ok := msg.ReplyTo.(*tg.MessageReplyHeader); ok {
			if id, ok := header.GetReplyToMsgID(); ok {
				replyTo = id
			}
		}
	}

	response := ""
	switch command.Name {
	case "start", "help":
		response = "TelegramDL Userbot\n\n-start / -help — mostrar esta ayuda\n-status — estado de las descargas\n-storage — espacio total y disponible del disco de descargas\n-history [página] — historial de descargas (10 por página; ej. -history 2)\n-speed [límite] — consultar o cambiar la velocidad (ej. -speed 5MB; -speed 0 ilimitado)\n-skip — omitir la descarga activa o la siguiente en cola\n-pause — pausar o reanudar la cola\n-cancel / -cancelall — cancelar las descargas pendientes\n-download [cantidad] [-o] — responder a un mensaje para descargarlo; con cantidad (ej. -download 5) revisa ese mensaje y los siguientes y descarga solo los que tengan multimedia; con -o usa el nombre original en lugar del caption"
	case "storage":
		response = userbotPlainStatusText(s.buildStorageMessageText())
	case "status":
		// Usa el mismo contenido del /status del Bot API, sin estadísticas históricas.
		response = userbotPlainStatusText(s.buildStatusMessageText())
	case "history":
		page := 1
		if len(command.Args) > 1 {
			response = "Uso: -history [página]. Ejemplo: -history 2."
			break
		}
		if len(command.Args) == 1 {
			parsed, err := strconv.Atoi(command.Args[0])
			if err != nil || parsed < 1 {
				response = "La página debe ser un número entero mayor que cero. Ejemplo: -history 2."
				break
			}
			page = parsed
		}
		historyStarted := time.Now()
		historyItems := s.botHistoryItems()
		response = userbotHistoryText(historyItems, page)
		log.Printf("[USERBOT] history page=%d items=%d build_time=%s", page, len(historyItems), time.Since(historyStarted))
	case "speed":
		s.mu.RLock()
		current := s.config.SpeedLimit
		s.mu.RUnlock()
		if len(command.Args) == 0 {
			response = "Límite actual: " + formatBotSpeedLimit(current) + "\nUso: -speed 5MB (o -speed 0 para ilimitado)."
			break
		}
		if len(command.Args) != 1 {
			response = "Uso: -speed 5MB (o -speed 0 para ilimitado)."
			break
		}
		requested, err := parseBotSpeedArgument(command.Args[0])
		if err != nil {
			response = "Formato inválido. Usa -speed 5MB, -speed 500KB o -speed 0."
			break
		}
		s.mu.Lock()
		next := s.config
		if requested.Value == 0 {
			requested.Unit = next.SpeedLimit.Unit
			if requested.Unit == "" {
				requested.Unit = "MB"
			}
		}
		next.SpeedLimit = requested
		next = config.NormalizeConfig(next)
		if s.storage == nil || s.storage.SaveConfig(next) != nil {
			s.mu.Unlock()
			response = "No se pudo guardar el límite de velocidad."
			break
		}
		s.config = next
		s.mu.Unlock()
		s.downloader.UpdateConfig(next)
		s.broadcastState()
		response = "Límite de velocidad actualizado: " + formatBotSpeedLimit(next.SpeedLimit)
	case "skip":
		items := s.downloader.GetDownloads()
		var target *storage.DownloadItem
		for i := range items {
			if items[i].Status == "downloading" {
				target = &items[i]
				break
			}
		}
		if target == nil {
			for i := range items {
				if items[i].Status == "queued" {
					target = &items[i]
					break
				}
			}
		}
		if target == nil || s.downloader.CancelDownload(target.ID) != nil {
			response = "No hay ninguna descarga activa o pendiente para omitir."
		} else {
			s.broadcastState()
			response = "Descarga omitida: " + target.FileName
		}
	case "pause":
		items := s.downloader.GetDownloads()
		active, paused := false, false
		for _, item := range items {
			if item.Status == "downloading" || item.Status == "queued" {
				active = true
			}
			if item.Status == "paused" {
				paused = true
			}
		}
		if active {
			s.downloader.PauseAll()
			response = "Cola de descargas pausada."
		} else if paused {
			s.downloader.ResumeAll(ctx)
			response = "Cola de descargas reanudada."
		} else {
			response = "No hay descargas activas para pausar o reanudar."
		}
		s.broadcastState()
	case "cancel", "cancelall", "cancel_all":
		items := s.downloader.GetDownloads()
		active := false
		for _, item := range items {
			if item.Status == "downloading" || item.Status == "queued" || item.Status == "paused" {
				active = true
				break
			}
		}
		if active {
			s.downloader.CancelAll()
			s.broadcastState()
			response = "Todas las descargas pendientes han sido canceladas."
		} else {
			response = "No hay descargas pendientes para cancelar."
		}
	case "download":
		if replyTo <= 0 {
			response = "Responde al mensaje que contiene el archivo y vuelve a enviar -download."
			break
		}
		if len(command.Args) == 0 {
			jobID := config.NewID()
			item := storage.DownloadItem{
				ID: config.NewID(), JobID: jobID, MessageID: int64(replyTo),
				ChatID: chatID, Status: "queued", Source: "userbot",
				FileName: fmt.Sprintf("mensaje_%d", replyTo),
			}
			if s.downloader.QueueItem(item) == "" {
				response = "No se pudo añadir la descarga: la cola está llena."
			} else {
				s.broadcastState()
				response = fmt.Sprintf("Descarga del mensaje %d añadida a la cola.", replyTo)
			}
			break
		}
		options, err := parseUserbotDownloadOptions(command.Args)
		if err != nil {
			response = "Uso: -download [cantidad] [-o]. Ejemplo: -download 5 (revisa el mensaje respondido y los 4 siguientes y descarga los que tengan multimedia); añade -o para usar el nombre original en lugar del caption."
			break
		}
		count := options.Count
		fetchCtx, cancelFetch := context.WithTimeout(ctx, 20*time.Second)
		messages, err := s.downloader.FetchMessagesWindow(fetchCtx, chatID, replyTo, count)
		cancelFetch()
		if err != nil {
			log.Printf("[USERBOT] download fetch failed chat=%d reply=%d count=%d: %v", chatID, replyTo, count, err)
			response = "No se pudieron consultar los mensajes en Telegram. Inténtalo de nuevo."
			break
		}
		queued := 0
		rejected := 0
		for _, m := range messages {
			media := downloader.ExtractMediaInfo(m)
			if media == nil {
				continue
			}
			fileName := media.FileName
			if options.OriginalNames && strings.TrimSpace(media.OriginalFileName) != "" {
				fileName = media.OriginalFileName
			}
			item := storage.DownloadItem{
				ID: config.NewID(), JobID: config.NewID(), MessageID: int64(m.ID),
				ChatID: chatID, Status: "queued", Source: "userbot",
				FileName:         fileName,
				CaptionFileName:  media.CaptionFileName,
				OriginalFileName: media.OriginalFileName,
				Kind:             string(media.Kind),
				TotalStr:         config.FormatBytes(float64(media.FileSize)),
				TotalBytes:       media.FileSize,
			}
			if s.downloader.QueueItem(item) == "" {
				rejected++
				continue
			}
			queued++
		}
		if queued > 0 {
			s.broadcastState()
		}
		switch {
		case queued == 0 && rejected > 0:
			response = "No se pudo añadir la descarga: la cola está llena."
		case queued == 0:
			response = fmt.Sprintf("No se encontró multimedia descargable en los %d mensajes indicados.", len(messages))
		case queued == 1 && count == 1:
			response = fmt.Sprintf("Descarga del mensaje %d añadida a la cola.", replyTo)
		case rejected > 0:
			response = fmt.Sprintf("%d descargas con multimedia añadidas a la cola. %d no se pudieron añadir porque la cola está llena.", queued, rejected)
		default:
			response = fmt.Sprintf("%d descargas con multimedia añadidas a la cola.", queued)
		}
	}

	if response == "" {
		return nil
	}
	s.mu.RLock()
	ttlSeconds := s.config.UserbotMessageTTLSeconds
	s.mu.RUnlock()
	if ttlSeconds < 1 {
		ttlSeconds = 10
	}
	// Si el comando responde a un mensaje, ancla la respuesta al mensaje original.
	responseReplyToID := msg.ID
	if replyTo > 0 {
		responseReplyToID = replyTo
	}
	historySendStarted := time.Now()
	sendCtx, cancelSend := context.WithTimeout(ctx, 15*time.Second)
	responseID, err := s.clientMgr.SendMessageToPeerWithID(sendCtx, msg.PeerID, responseReplyToID, response)
	cancelSend()
	if err != nil {
		if command.Name == "history" {
			log.Printf("[USERBOT] history response send failed after %s: %v", time.Since(historySendStarted), err)
		}
		return err
	}
	// El borrado del comando no debe bloquear el dispatcher de Telegram ni
	// retrasar el procesamiento de los siguientes comandos.
	commandPeer := msg.PeerID
	commandMessageID := msg.ID
	go func() {
		deleteCtx, cancelDelete := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancelDelete()
		if err := s.clientMgr.DeleteMessageFromPeer(deleteCtx, commandPeer, commandMessageID); err != nil {
			log.Printf("[USERBOT] could not delete command message %d: %v", commandMessageID, err)
		}
	}()
	if responseID > 0 {
		time.AfterFunc(time.Duration(ttlSeconds)*time.Second, func() {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := s.clientMgr.DeleteMessageFromPeer(cleanupCtx, msg.PeerID, responseID); err != nil {
				log.Printf("[USERBOT] could not delete temporary reply %d: %v", responseID, err)
			}
		})
	}
	return nil
}

const (
	userbotHistoryPageSize     = 10
	userbotHistoryMaxNameRunes = 120
	userbotDownloadMaxRange    = 100
)

type userbotDownloadOptions struct {
	Count         int
	OriginalNames bool
}

// parseUserbotDownloadOptions interpreta los argumentos opcionales de
// -download: una cantidad positiva y/o el indicador -o para conservar el
// nombre original del archivo en lugar del caption. La cantidad por defecto es 1.
func parseUserbotDownloadOptions(args []string) (userbotDownloadOptions, error) {
	options := userbotDownloadOptions{Count: 1}
	countSet := false
	for _, arg := range args {
		switch strings.ToLower(strings.TrimSpace(arg)) {
		case "-o", "o", "--original", "-original", "original":
			options.OriginalNames = true
		default:
			if countSet {
				return userbotDownloadOptions{}, fmt.Errorf("too many arguments")
			}
			count, err := strconv.Atoi(arg)
			if err != nil || count < 1 || count > userbotDownloadMaxRange {
				return userbotDownloadOptions{}, fmt.Errorf("invalid download count")
			}
			options.Count = count
			countSet = true
		}
	}
	return options, nil
}

// userbotHistoryText genera una página compacta de texto plano. Los nombres se
// normalizan y limitan para que una entrada anómala no haga superar el límite
// de longitud de mensajes de Telegram.
func userbotHistoryText(items []storage.DownloadItem, page int) string {
	if len(items) == 0 {
		return "Historial de descargas\n\nTodavía no hay descargas completadas, canceladas o fallidas."
	}
	pageCount := (len(items) + userbotHistoryPageSize - 1) / userbotHistoryPageSize
	if page < 1 {
		page = 1
	}
	if page > pageCount {
		return fmt.Sprintf("Esa página no existe. El historial tiene %d páginas. Usa -history %d para ver la última.", pageCount, pageCount)
	}
	start := (page - 1) * userbotHistoryPageSize
	end := start + userbotHistoryPageSize
	if end > len(items) {
		end = len(items)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Historial de descargas — Página %d/%d\n", page, pageCount)
	fmt.Fprintf(&b, "Mostrando %d–%d de %d\n\n", start+1, end, len(items))
	for i := start; i < end; i++ {
		item := items[i]
		name := strings.TrimSpace(item.FileName)
		if name == "" {
			name = strings.TrimSpace(item.OriginalFileName)
		}
		if name == "" {
			name = fmt.Sprintf("Mensaje %d", item.MessageID)
		}
		name = strings.NewReplacer("\r", " ", "\n", " ").Replace(name)
		runes := []rune(name)
		if len(runes) > userbotHistoryMaxNameRunes {
			name = string(runes[:userbotHistoryMaxNameRunes-1]) + "…"
		}
		status := "Cancelada"
		switch item.Status {
		case "completed":
			status = "Completada"
		case "failed":
			status = "Fallida"
		}
		size := strings.TrimSpace(item.TotalStr)
		if size == "" && item.TotalBytes > 0 {
			size = config.FormatBytes(float64(item.TotalBytes))
		}
		if size == "" {
			size = "tamaño desconocido"
		}
		fmt.Fprintf(&b, "%d. %s\n   %s · %s\n", i+1, name, status, size)
	}
	return b.String()
}

// userbotPlainStatusText adapta el texto HTML del Bot API a texto plano MTProto.
func userbotPlainStatusText(status string) string {
	replacer := strings.NewReplacer(
		"<b>", "", "</b>", "",
		"<i>", "", "</i>", "",
		"<code>", "", "</code>", "",
	)
	return html.UnescapeString(replacer.Replace(status))
}

func userbotChatID(peer tg.PeerClass) (int64, bool) {
	switch p := peer.(type) {
	case *tg.PeerUser:
		return p.UserID, true
	case *tg.PeerChat:
		return -p.ChatID, true
	case *tg.PeerChannel:
		id, err := strconv.ParseInt(fmt.Sprintf("-100%d", p.ChannelID), 10, 64)
		return id, err == nil
	default:
		return 0, false
	}
}
