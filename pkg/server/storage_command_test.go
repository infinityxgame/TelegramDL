package server

import (
	"strings"
	"testing"

	"tgdown/pkg/downloader"
)

func TestStorageUsageMessageText(t *testing.T) {
	disk := &downloader.DiskInfo{
		Total:    100,
		Free:     25,
		TotalStr: "100 GB",
		FreeStr:  "25 GB",
		Percent:  75,
	}

	got := storageUsageMessageText(disk)
	bar := strings.Repeat("⬢", 15) + strings.Repeat("⬡", 5)
	if !strings.Contains(got, bar+" 75.0%") {
		t.Fatalf("storage message should use the status-style 20-segment bar: %s", got)
	}
	if !strings.Contains(got, "<b>Espacio total:</b> 100 GB") {
		t.Fatalf("storage message should show total capacity: %s", got)
	}
	if !strings.Contains(got, "<b>Espacio disponible:</b> 25 GB") {
		t.Fatalf("storage message should show actual available space: %s", got)
	}
}

func TestStorageUsageMessageTextClampsPercentage(t *testing.T) {
	disk := &downloader.DiskInfo{Total: 100, Free: 0, Percent: 150}
	got := storageUsageMessageText(disk)
	if !strings.Contains(got, strings.Repeat("⬢", 20)+" 100.0%") {
		t.Fatalf("percentage should be clamped to 100: %s", got)
	}
}

func TestStorageUsageMessageTextRejectsMissingDisk(t *testing.T) {
	if got := storageUsageMessageText(nil); !strings.Contains(got, "No se pudo obtener") {
		t.Fatalf("unexpected nil-disk response: %s", got)
	}
}
