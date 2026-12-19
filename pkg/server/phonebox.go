package server

import (
	"math"

	"tgdown/pkg/config"
	"tgdown/pkg/i18n"
	"tgdown/pkg/logbus"
	"tgdown/pkg/phonebox"
	"tgdown/pkg/storage"
)

const (
	// Topes de lo que se envía al widget: lo que cabe en una pantalla de
	// teléfono, y siempre muy por debajo de los 64 KB que admite PhoneBox.
	phoneBoxPendingItems = 24
	phoneBoxHistoryItems = 8
	phoneBoxNameRunes    = 160
)

// newPhoneBoxReporter conecta las descargas con el plugin de PhoneBox.
func (s *Server) newPhoneBoxReporter() *phonebox.Reporter {
	return phonebox.New(s.phoneBoxStatus, func(err error) {
		logbus.Warn(logbus.CatServer, i18n.T("server.phoneBoxError", err), "")
	})
}

func (s *Server) phoneBoxStatus() phonebox.Status {
	st := buildPhoneBoxStatus(s.downloader.GetDownloads())
	stats := s.downloader.GetSessionStats()
	st.Completed = stats.Completed
	st.Failed = stats.Failed
	if st.Active > 0 {
		st.SpeedBytes = s.downloader.GetTotalSpeedBytes()
	}
	s.mu.RLock()
	if s.cachedDisk != nil {
		// Redondeado a 100 MB: si no, cualquier programa que escriba en el
		// disco provocaría un envío nuevo con la cola parada.
		const step = 100 << 20
		st.DiskFree = int64(s.cachedDisk.Free) / step * step
		st.DiskTotal = int64(s.cachedDisk.Total)
	}
	s.mu.RUnlock()
	return st
}

// buildPhoneBoxStatus resume la lista, que llega con lo pendiente primero y el
// historial después. Lo que se está bajando va siempre delante, para que una
// cola larga no lo deje fuera del recorte.
func buildPhoneBoxStatus(downloads []storage.DownloadItem) phonebox.Status {
	st := phonebox.Status{Schema: 1, AppVersion: config.AppVersion, Items: []phonebox.Item{}}
	var active, waiting, history []phonebox.Item
	for i := range downloads {
		d := &downloads[i]
		switch d.Status {
		case "downloading":
			st.Active++
			active = append(active, phoneBoxItem(d))
		case "queued", "pending", "paused":
			if d.Status == "paused" {
				st.Paused++
			} else {
				st.Queued++
			}
			if len(waiting) < phoneBoxPendingItems {
				waiting = append(waiting, phoneBoxItem(d))
			}
		default:
			if len(history) < phoneBoxHistoryItems {
				history = append(history, phoneBoxItem(d))
			}
		}
	}
	pending := append(active, waiting...)
	if len(pending) > phoneBoxPendingItems {
		pending = pending[:phoneBoxPendingItems]
	}
	st.Items = append(append(st.Items, pending...), history...)
	return st
}

func phoneBoxItem(d *storage.DownloadItem) phonebox.Item {
	item := phonebox.Item{
		ID:       d.ID,
		Name:     d.FileName,
		Kind:     d.Kind,
		Status:   d.Status,
		Progress: math.Round(d.Progress*10) / 10,
		Current:  d.CurrentBytes,
		Total:    d.TotalBytes,
	}
	if name := []rune(item.Name); len(name) > phoneBoxNameRunes {
		item.Name = string(name[:phoneBoxNameRunes])
	}
	if d.Status == "downloading" {
		item.Speed = d.Speed
		item.ETA = d.ETA
	}
	return item
}
