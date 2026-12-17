package server

import (
	"context"
	"html"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"tgdown/pkg/config"
	"tgdown/pkg/storage"
	"tgdown/pkg/userbot"
)

// handleUserbotMessage procesa exclusivamente comandos escritos por el dueño
// de la cuenta. El callback está separado del listener y del Bot API.
func (s *Server) handleUserbotMessage(ctx context.Context, _ tg.Entities, msg *tg.Message) error {
	if msg == nil || msg.EditDate != 0 || s.downloader == nil || s.clientMgr == nil {
		return nil
	}
	// Saved Messages can arrive as a PeerUser pointing to the account itself.
	// Some update variants do not carry Out consistently, so accept that peer
	// only after verifying it against the authenticated account identity.
	if !msg.Out {
		peer, isUserPeer := msg.PeerID.(*tg.PeerUser)
		if !isUserPeer {
			return nil
		}
		selfID, _, err := s.clientMgr.GetSelfInfo(ctx)
		if err != nil || peer.UserID != selfID {
			return nil
		}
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
			if id, ok := header.GetReplyToMsgID(); ok { replyTo = id }
		}
	}

	response := ""
	switch command.Name {
	case "start", "help":
		response = "TelegramDL Userbot\n\n-start / -help — mostrar esta ayuda\n-status — estado de las descargas\n-history [página] — historial de descargas (10 por página)\n-delete número o inicio-fin — elimina una descarga o un rango del historial\n-speed [límite] — consultar o cambiar la velocidad (ej. -speed 5MB; -speed 0 ilimitado)\n-skip — omitir la descarga activa o la siguiente en cola\n-pause — pausar o reanudar la cola\n-cancel / -cancelall — cancelar las descargas pendientes\n-download — responder a un archivo con este comando para descargarlo"
	case "status":
		// Usa el mismo contenido del /status del Bot API, sin estadísticas históricas.
		response = userbotPlainStatusText(s.buildStatusMessageText())
	case "history":
		page := 1
		if len(command.Args) > 1 {
			response = "Uso: -history o -history 2 para abrir una página concreta."
			break
		}
		if len(command.Args) == 1 {
			parsed, err := strconv.Atoi(command.Args[0])
			if err != nil || parsed < 1 {
				response = "La página debe ser un número mayor que cero. Ejemplo: -history 2."
				break
			}
			page = parsed
		}
		response = userbotHistoryPage(s, page)
	case "delete":
		if len(command.Args) != 1 {
			response = "Uso: -delete número o -delete inicio-fin. Ejemplo: -delete 1-10. Consulta -history para ver la numeración."
			break
		}
		start, end, valid := userbot.ParseDeleteRange(command.Args[0])
		if !valid {
			response = "Rango inválido. Usa un número o un rango ascendente, por ejemplo -delete 3 o -delete 1-10."
			break
		}
		items := userbotHistoryItems(s)
		if start > len(items) || end > len(items) {
			response = fmt.Sprintf("El rango %d-%d supera las %d descargas del historial actual. Consulta -history.", start, end, len(items))
			break
		}
		deleted, failed := 0, 0
		for i := start - 1; i < end; i++ {
			item := items[i]
			if err := s.downloader.DeleteDownload(item.ID, true); err != nil {
				failed++
				log.Printf("[USERBOT] could not delete history item %s: %v", item.ID, err)
				continue
			}
			deleted++
		}
		if deleted > 0 {
			s.broadcastState()
		}
		if start == end {
			if failed > 0 {
				response = "No se pudo eliminar la descarga número " + strconv.Itoa(start) + "."
			} else {
				response = "Descarga eliminada: " + items[start-1].FileName
			}
		} else {
			response = fmt.Sprintf("Eliminación del rango %d-%d finalizada: %d eliminadas, %d errores.", start, end, deleted, failed)
		}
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
	// Si el comando responde a un mensaje, ancla la respuesta al mensaje original.
	responseReplyToID := msg.ID
	if replyTo > 0 {
		responseReplyToID = replyTo
	}
	responseID, err := s.clientMgr.SendMessageToPeerWithID(ctx, msg.PeerID, responseReplyToID, response)
	if err != nil { return err }
	// Remove the command as soon as it has been handled. The reply remains
	// visible for the configured lifetime.
	deleteCtx, cancelDelete := context.WithTimeout(context.Background(), 8*time.Second)
	if err := s.clientMgr.DeleteMessageFromPeer(deleteCtx, msg.PeerID, msg.ID); err != nil {
		// Deletion failure must not hide an otherwise successful command.
		log.Printf("[USERBOT] could not delete command message %d: %v", msg.ID, err)
	}
	cancelDelete()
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

// userbotHistoryItems devuelve solo las descargas terminales que aparecen en el historial del bot.
func userbotHistoryItems(s *Server) []storage.DownloadItem {
	if s == nil || s.downloader == nil {
		return nil
	}
	items := s.downloader.GetDownloads()
	filtered := make([]storage.DownloadItem, 0, len(items))
	for _, item := range items {
		if item.Status == "completed" || item.Status == "cancelled" || item.Status == "failed" {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// userbotHistoryPage muestra diez registros por página. La numeración es global
// para que -delete use el mismo número que aparece en cualquier página.
func userbotHistoryPage(s *Server, page int) string {
	items := userbotHistoryItems(s)
	if len(items) == 0 {
		return "Historial de descargas\n\nNo hay descargas completadas, canceladas o fallidas."
	}
	const pageSize = 10
	pageCount := (len(items) + pageSize - 1) / pageSize
	if page > pageCount {
		page = pageCount
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		item := items[i]
		status := "Cancelado"
		switch item.Status {
		case "completed":
			status = "Completado"
		case "failed":
			status = "Fallido"
		}
		name := strings.NewReplacer("\n", " ", "\r", " ").Replace(item.FileName)
		if name == "" {
			name = item.ID
		}
		size := item.TotalStr
		if size == "" {
			size = "tamaño desconocido"
		}
		lines = append(lines, fmt.Sprintf("%d. %s — %s — %s", i+1, name, status, size))
	}
	return fmt.Sprintf("Historial de descargas (%d–%d de %d) — página %d/%d\n\n%s\n\nPara eliminar una descarga: -delete número. Para eliminar un rango: -delete inicio-fin.", start+1, end, len(items), page, pageCount, strings.Join(lines, "\n"))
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
