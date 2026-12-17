package server

import (
	"context"
	"fmt"
	"strings"
	"strconv"

	"github.com/gotd/td/tg"

	"infinityxgame/TelegramDL/pkg/config"
	"infinityxgame/TelegramDL/pkg/storage"
	"infinityxgame/TelegramDL/pkg/userbot"
)

// handleUserbotMessage procesa exclusivamente comandos escritos por el dueño
// de la cuenta. El callback está separado del listener y del Bot API.
func (s *Server) handleUserbotMessage(ctx context.Context, _ tg.Entities, msg *tg.Message) error {
	if msg == nil || !msg.Out || msg.FwdFrom != nil || msg.EditDate != 0 {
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
			replyTo = header.ReplyToMsgID
		}
	}

	response := ""
	switch command.Name {
	case "start", "help":
		response = "TelegramDL Userbot\n\n-start — mostrar esta ayuda\n-help — mostrar esta ayuda\n-status — estado de las descargas\n-history — últimas descargas\n-download — descargar el archivo del mensaje al que respondiste"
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
	return s.clientMgr.SendMessageToPeer(ctx, msg.PeerID, msg.ID, response)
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
