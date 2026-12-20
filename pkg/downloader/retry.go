package downloader

// Reintentos de descarga: clasifica que errores vale la pena reintentar y
// aplica backoff entre intentos.

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"tgdown/pkg/i18n"
)

func (e *Engine) executeDownloadWithRetry(ctx context.Context, itemID string) error {
	// Un intento inicial y hasta tres reintentos. El backoff (2, 4 y 8 s)
	// evita golpear Telegram continuamente cuando la conexión está inestable.
	const maxAttempts = 4
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err = e.executeDownload(ctx, itemID)
		if err == nil || !isRetryableDownloadError(err) || attempt == maxAttempts {
			return err
		}

		if isExpiredFileReference(err) {
			// El mensaje en caché puede contener precisamente la referencia
			// caducada. Forzar una nueva consulta en el siguiente intento. Con un
			// efímero no hay consulta posible: descartarlo solo perdería el
			// único mensaje que tenemos.
			e.mu.Lock()
			if it, ok := e.downloads[itemID]; !ok || !it.IsEphemeral() {
				delete(e.messageCache, itemID)
			}
			e.mu.Unlock()
		}

		backoff := time.Duration(2<<(attempt-1)) * time.Second
		log.Printf("[DOWNLOAD] %s", i18n.T("downloads.retrying", itemID, backoff, attempt, maxAttempts-1, err))
		timer := time.NewTimer(backoff)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
	return err
}

func isExpiredFileReference(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToUpper(err.Error())
	return strings.Contains(message, "FILE_REFERENCE_EXPIRED") ||
		strings.Contains(message, "FILE REFERENCE EXPIRED")
}

func isRetryableDownloadError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, errDownloadAlreadyExists) {
		return false
	}
	// Un mensaje borrado o inexistente no mejora reintentando: se descarta
	// arriba, y hasta ahora se le daba una segunda vuelta para nada porque el
	// texto del error no coincidía con ninguna de las cadenas de abajo.
	if errors.Is(err, errMissingMessage) || errors.Is(err, errEphemeralExpired) {
		return false
	}
	// La reserva de disco no se arregla reintentando: el segundo intento
	// volvería a pararse en el mismo sitio. La tarea queda en pausa.
	if errors.Is(err, errDiskReserve) {
		return false
	}
	message := strings.ToLower(err.Error())
	for _, permanent := range []string{
		"message not found",
		"mensaje no encontrado",
		"no downloadable media",
		"no contiene multimedia",
		"no space",
		"espacio",
		"file already exists",
		"archivo ya existe",
		"error opening file",
		"error al abrir archivo",
		"error preparing file",
		"error al preparar archivo",
		"error finalizing file",
		"error al finalizar archivo",
	} {
		if strings.Contains(message, permanent) {
			return false
		}
	}
	return true
}
