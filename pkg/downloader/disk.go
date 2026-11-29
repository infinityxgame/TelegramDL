package downloader

import (
	"errors"
	"math"
	"path/filepath"
	"time"

	"tgdown/pkg/config"
	"tgdown/pkg/i18n"
	"tgdown/pkg/logbus"
	"tgdown/pkg/storage"
)

type DiskInfo struct {
	Total            int64   `json:"total"`
	Free             int64   `json:"free"`
	ProjectedFree    int64   `json:"projected_free"`
	TotalStr         string  `json:"total_str"`
	FreeStr          string  `json:"free_str"`
	ProjectedFreeStr string  `json:"projected_free_str"`
	Percent          float64 `json:"percent"`
	Status           string  `json:"status"`
}

func GetDiskUsage(path string, activeDownloads ...storage.DownloadItem) (*DiskInfo, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}

	free, total, err := getPlatformDiskSpace(absPath)
	if err != nil {
		return nil, err
	}

	var projectedNeeded int64
	for _, item := range activeDownloads {
		if item.Status == "pending" || item.Status == "queued" || item.Status == "downloading" || item.Status == "paused" {
			remaining := item.TotalBytes - item.CurrentBytes
			if remaining > 0 {
				projectedNeeded += remaining
			}
		}
	}

	projectedFree := free - projectedNeeded
	displayFree := projectedFree
	if displayFree < 0 {
		displayFree = 0
	}

	percent := 0.0
	if total > 0 {
		percent = (1.0 - (float64(displayFree) / float64(total))) * 100.0
	}
	percent = math.Round(percent*10) / 10

	status := "green"
	if total > 0 && (float64(displayFree)/float64(total)) <= 0.1 {
		status = "red"
	}

	projFreeStr := config.FormatBytes(float64(projectedFree))
	if projectedFree < 0 {
		projFreeStr = "-" + config.FormatBytes(float64(-projectedFree))
	}

	return &DiskInfo{
		Total:            total,
		Free:             free,
		ProjectedFree:    projectedFree,
		TotalStr:         config.FormatBytes(float64(total)),
		FreeStr:          config.FormatBytes(float64(free)),
		ProjectedFreeStr: projFreeStr,
		Percent:          percent,
		Status:           status,
	}, nil
}

// errDiskReserve corta la escritura de una descarga cuando el disco libre baja
// del espacio mínimo reservado en Ajustes. No es un fallo de la descarga: la
// tarea queda en pausa y se puede reanudar cuando el usuario libere espacio.
var errDiskReserve = errors.New("free disk space below the configured reserve")

// diskReserveCheckInterval limita cada cuánto se consulta el espacio libre.
// Comprobarlo en cada bloque descargado serían cientos de llamadas al sistema
// por segundo sin ganar precisión: entre dos comprobaciones solo pueden entrar
// los bloques que ya estaban en vuelo, que es el margen pequeño aceptado.
const diskReserveCheckInterval = time.Second

// diskReserveBytes devuelve la reserva mínima configurada, en bytes. 0
// significa que el ajuste está desactivado.
func (e *Engine) diskReserveBytes() int64 {
	e.mu.RLock()
	limit := e.config.MinFreeSpace
	e.mu.RUnlock()
	return limit.Bytes()
}

// DiskReserveLow indica si la última comprobación encontró el disco por debajo
// de la reserva mínima. El panel lo usa para explicar por qué se pausaron las
// descargas, sin depender del texto del error, que cambia con el idioma.
func (e *Engine) DiskReserveLow() bool {
	e.diskCheckMu.Lock()
	defer e.diskCheckMu.Unlock()
	return e.diskLow
}

// checkDiskReserve comprueba que en el volumen de descargas quede al menos el
// espacio reservado en Ajustes. Devuelve errDiskReserve cuando el disco ya está
// por debajo. Con force se ignora la caché de un segundo, que es lo que hace la
// comprobación previa al arrancar cada descarga.
func (e *Engine) checkDiskReserve(force bool) error {
	return e.checkDiskReserveNeeded(0, force)
}

// checkDiskReserveNeeded comprueba que en el volumen de descargas quede al menos el
// espacio reservado en Ajustes más los neededBytes adicionales requeridos.
func (e *Engine) checkDiskReserveNeeded(neededBytes int64, force bool) error {
	reserve := e.diskReserveBytes()
	if reserve <= 0 {
		// Con la reserva desactivada se limpia el aviso para que el panel no
		// siga mostrando el modal de pausa por disco bajo.
		e.diskCheckMu.Lock()
		if e.diskLow || e.diskCheckFailed {
			e.diskLow = false
			e.diskCheckFailed = false
		}
		e.diskCheckMu.Unlock()
		return nil
	}

	e.diskCheckMu.Lock()
	if !force && !e.diskCheckTime.IsZero() && time.Since(e.diskCheckTime) < diskReserveCheckInterval {
		low := e.diskLow
		e.diskCheckMu.Unlock()
		if low {
			return errDiskReserve
		}
		return nil
	}
	e.diskCheckTime = time.Now()
	e.diskCheckMu.Unlock()

	e.mu.RLock()
	folder := e.config.DownloadFolder
	e.mu.RUnlock()

	free, _, err := getPlatformDiskSpace(folder)
	if err != nil {
		// Sin poder consultar el disco no se bloquea la descarga: la reserva es
		// una salvaguarda, no un requisito para descargar. Se avisa solo la
		// primera vez de cada racha, para no llenar el registro cada segundo.
		e.diskCheckMu.Lock()
		wasFailed := e.diskCheckFailed
		e.diskCheckFailed = true
		e.diskCheckMu.Unlock()
		if !wasFailed {
			logbus.Warn(logbus.CatDownloads,
				i18n.T("downloads.diskCheckFailed"), err.Error())
		}
		return nil
	}

	low := free < reserve || (neededBytes > 0 && free < reserve+neededBytes)
	e.diskCheckMu.Lock()
	wasLow := e.diskLow
	e.diskLow = low
	e.diskCheckFailed = false
	e.diskCheckMu.Unlock()

	if low && !wasLow {
		logbus.Warn(logbus.CatDownloads,
			i18n.T("downloads.diskReserveReached", config.FormatBytes(float64(reserve))),
			i18n.T("downloads.diskReserveReachedDetail", config.FormatBytes(float64(free))))
	}
	if low {
		return errDiskReserve
	}
	return nil
}
