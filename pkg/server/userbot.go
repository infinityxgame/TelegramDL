package server

import (
	"context"
	"fmt"
	"log"
	"strings"
	"strconv"
	"time"

	"github.com/gotd/td/tg"

	"tgdown/pkg/config"
	"tgdown/pkg/storage"
	"tgdown/pkg/userbot"
)

// handleUserbotMessage procesa exclusivamente comandos escritos por el dueño
// de la cuenta. El callback está separado del listener y del Bot API.
func (s *Server) handleUserbotMessage(ctx context.Context, _ tg.Entities, msg *tg.Message) error {
	if msg == nil || !msg.Out || msg.FwdFrom != nil || msg.EditDate != 0 || s.downloader == nil || s.clientMgr == nil {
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
			if id, ok := header.GetReplyToMsgID(); ok { replyTo = id }
		}
	}

	response := ""
	switch command.Name {
	case "start", "help":
		response = "TelegramDL Userbot\n\n-start / -help — mostrar esta ayuda\n-status — estado de las descargas\n-history — últimas descargas\n-speed [límite] — consultar o cambiar la velocidad (ej. -speed 5MB; -speed 0 ilimitado)\n-skip — omitir la descarga activa o la siguiente en cola\n-pause — pausar o reanudar la cola\n-cancel / -cancelall — cancelar las descargas pendientes\n-download — responder a un archivo con este comando para descargarlo"
	case "status":
		items := s.downloader.GetDownloads()
		counts := map[string]int{"queued": 0, "downloading": 0, "completed": 0, "failed": 0, "cancelled": 0}
		for _, item := range items {
			if _, exists := counts[item.Status]; exists {
				counts[item.Status]++
			}
		}
		response = fmt.Sprintf("TelegramDL — Estado\nEn cola: %d\nDescargando: %d\nCompletadas: %d\nFallidas: %d\nCanceladas: %d",
			counts["queued"], counts["downloading"], counts["completed"], counts["failed"], counts["cancelled"])
	case "history":
		items := s.downloader.GetDownloads()
		if len(items) == 0 {
			response = "Todavía no hay descargas en el historial."
			break
		}
		start := len(items) - 10
		if start < 0 {
			start = 0
		}
		var lines []string
		for i := len(items) - 1; i >= start; i-- {
			item := items[i]
			name := strings.TrimSpace(item.FileName)
			if name == "" {
				name = fmt.Sprintf("Mensaje %d", item.MessageID)
			}
			lines = append(lines, fmt.Sprintf("• %s — %s", name, item.Status))
		}
		response = "Últimas descargas:\n" + strings.Join(lines, "\n")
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
			if requested.Unit == "" { requested.Unit = "MB" }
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
			if items[i].Status == "downloading" { target = &items[i]; break }
		}
		if target == nil {
			for i := range items {
				if items[i].Status == "queued" { target = &items[i]; break }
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
			if item.Status == "downloading" || item.Status == "queued" { active = true }
			if item.Status == "paused" { paused = true }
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
			if item.Status == "downloading" || item.Status == "queued" || item.Status == "paused" { active = true; break }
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
	}

	if response == "" {
		return nil
	}
	s.mu.RLock()
	ttlSeconds := s.config.UserbotMessageTTLSeconds
	s.mu.RUnlock()
	if ttlSeconds < 1 { ttlSeconds = 10 }
	responseID, err := s.clientMgr.SendMessageToPeerWithID(ctx, msg.PeerID, msg.ID, response)
	if err != nil { return err }
	// Remove the command as soon as it has been handled. The reply remains
	// visible for the configured lifetime, except history which remains persistent.
	deleteCtx, cancelDelete := context.WithTimeout(context.Background(), 8*time.Second)
	if err := s.clientMgr.DeleteMessageFromPeer(deleteCtx, msg.PeerID, msg.ID); err != nil {
		// Deletion failure must not hide an otherwise successful command.
		log.Printf("[USERBOT] could not delete command message %d: %v", msg.ID, err)
	}
	cancelDelete()
	if command.Name != "history" && responseID > 0 {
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
