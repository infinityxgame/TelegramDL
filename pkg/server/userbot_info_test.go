package server

import (
	"strings"
	"testing"

	"tgdown/pkg/config"
	"tgdown/pkg/downloader"
	"tgdown/pkg/i18n"
)

func TestUserbotMediaInfoText(t *testing.T) {
	previous := i18n.Language()
	defer i18n.SetLanguage(previous)
	i18n.SetLanguage(i18n.LangES)

	size := int64(11162)
	got := userbotMediaInfoText(669173, 5004180573, &downloader.MediaInfo{
		FileName: "sticker.webp",
		Kind:     downloader.KindSticker,
		FileSize: size,
	})
	want := strings.Join([]string{
		"🧩 Media Info · Sticker",
		"",
		"• ID: 669173  |  Chat: 5004180573",
		"• Tamaño: " + config.FormatBytes(float64(size)),
		"• Archivo: sticker.webp (nombre por defecto)",
		"• Original: —",
	}, "\n")
	if got != want {
		t.Fatalf("userbotMediaInfoText() = %q, want %q", got, want)
	}

	withOriginal := userbotMediaInfoText(10, 20, &downloader.MediaInfo{
		FileName:         "default.jpg",
		OriginalFileName: "original.png",
		Kind:             downloader.KindPhoto,
	})
	for _, wantPart := range []string{
		"🧩 Media Info · Foto",
		"• Archivo: default.jpg (nombre por defecto)",
		"• Original: original.png",
	} {
		if !strings.Contains(withOriginal, wantPart) {
			t.Fatalf("userbotMediaInfoText() = %q, missing %q", withOriginal, wantPart)
		}
	}

	i18n.SetLanguage(i18n.LangEN)
	english := userbotMediaInfoText(10, 20, &downloader.MediaInfo{
		FileName:         "default.jpg",
		OriginalFileName: "original.png",
		Kind:             downloader.KindFile,
		FileSize:         size,
	})
	for _, wantPart := range []string{
		"🧩 Media Info · File",
		"• Size: " + config.FormatBytes(float64(size)),
		"• File: default.jpg (default name)",
		"• Original: original.png",
	} {
		if !strings.Contains(english, wantPart) {
			t.Fatalf("userbotMediaInfoText(en) = %q, missing %q", english, wantPart)
		}
	}
}
