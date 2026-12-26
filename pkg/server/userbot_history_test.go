package server

import (
	"strings"
	"testing"

	"tgdown/pkg/storage"
)

func TestUserbotHistoryTextPagination(t *testing.T) {
	items := make([]storage.DownloadItem, 11)
	for i := range items {
		items[i] = storage.DownloadItem{
			FileName:   "archivo",
			Status:     "completed",
			TotalBytes: 1024,
		}
	}

	pageOne := userbotHistoryText(items, 1)
	if !strings.Contains(pageOne, "Página 1/2") || !strings.Contains(pageOne, "Mostrando 1–10 de 11") {
		t.Fatalf("unexpected first page: %s", pageOne)
	}
	if !strings.Contains(pageOne, "10. archivo") || strings.Contains(pageOne, "11. archivo") {
		t.Fatalf("first page should contain only items 1–10: %s", pageOne)
	}

	pageTwo := userbotHistoryText(items, 2)
	if !strings.Contains(pageTwo, "Página 2/2") || !strings.Contains(pageTwo, "Mostrando 11–11 de 11") || !strings.Contains(pageTwo, "11. archivo") {
		t.Fatalf("unexpected second page: %s", pageTwo)
	}
}

func TestUserbotHistoryTextHandlesEmptyAndInvalidPages(t *testing.T) {
	if got := userbotHistoryText(nil, 1); !strings.Contains(got, "Todavía no hay descargas") {
		t.Fatalf("unexpected empty history response: %s", got)
	}
	items := []storage.DownloadItem{{FileName: "archivo", Status: "failed"}}
	if got := userbotHistoryText(items, 2); !strings.Contains(got, "-history 1") {
		t.Fatalf("out-of-range page should suggest the last page: %s", got)
	}
}

func TestUserbotHistoryTextTruncatesLongNames(t *testing.T) {
	longName := strings.Repeat("á", userbotHistoryMaxNameRunes+50)
	got := userbotHistoryText([]storage.DownloadItem{{FileName: longName, Status: "completed"}}, 1)
	if strings.Contains(got, longName) || !strings.Contains(got, "…") {
		t.Fatalf("long filename was not safely truncated: %s", got)
	}
}
