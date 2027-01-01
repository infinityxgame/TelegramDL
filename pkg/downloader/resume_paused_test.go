package downloader

import (
	"context"
	"testing"

	"tgdown/pkg/config"
	"tgdown/pkg/storage"
	"tgdown/pkg/telegram"
)

func TestResumePausedOnlyResumesPausedItems(t *testing.T) {
	cm := telegram.NewClientManager()
	if err := cm.InitClient("1234567", "0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatalf("InitClient: %v", err)
	}
	t.Cleanup(cm.Stop)

	cfg := config.DefaultConfig()
	cfg.DownloadFolder = t.TempDir()
	eng := NewEngine(cm, nil, cfg)

	eng.mu.Lock()
	eng.downloads["paused"] = &storage.DownloadItem{
		ID: "paused", ChatID: 10, MessageID: 1, Status: "paused", CreatedAt: 1,
	}
	eng.pauseStates["paused"] = true
	eng.downloads["failed"] = &storage.DownloadItem{
		ID: "failed", ChatID: 10, MessageID: 2, Status: "failed", CreatedAt: 2,
	}
	eng.downloads["done"] = &storage.DownloadItem{
		ID: "done", ChatID: 10, MessageID: 3, Status: "completed", CreatedAt: 3,
	}
	eng.mu.Unlock()

	eng.ResumePaused(context.Background())

	waitForCondition(t, "la descarga pausada se reanuda", func() bool {
		return eng.statusOf("paused") == "downloading"
	})
	if got := eng.statusOf("failed"); got != "failed" {
		t.Fatalf("failed status = %q, want failed", got)
	}
	if got := eng.statusOf("done"); got != "completed" {
		t.Fatalf("completed status = %q, want completed", got)
	}

	eng.CancelAll()
	waitForCondition(t, "la descarga reanudada se detiene", func() bool {
		return !eng.inFlight("paused")
	})
}
