package scanner

import (
	"reflect"
	"testing"

	"github.com/gotd/td/tg"

	"tgdown/pkg/downloader"
)

func TestGetUnscannedRanges(t *testing.T) {
	tests := []struct {
		name     string
		covered  []DateRange
		reqStart int64
		reqEnd   int64
		expected []DateRange
	}{
		{
			name:     "no covered ranges",
			covered:  nil,
			reqStart: 100,
			reqEnd:   200,
			expected: []DateRange{{StartTS: 100, EndTS: 200}},
		},
		{
			name:     "fully covered range",
			covered:  []DateRange{{StartTS: 50, EndTS: 250}},
			reqStart: 100,
			reqEnd:   200,
			expected: nil,
		},
		{
			name:     "partially covered - extension to the past",
			covered:  []DateRange{{StartTS: 100, EndTS: 200}},
			reqStart: 50,
			reqEnd:   180,
			expected: []DateRange{{StartTS: 50, EndTS: 99}},
		},
		{
			name:     "partially covered - extension to the future",
			covered:  []DateRange{{StartTS: 100, EndTS: 200}},
			reqStart: 150,
			reqEnd:   250,
			expected: []DateRange{{StartTS: 201, EndTS: 250}},
		},
		{
			name:     "partially covered - extension both sides",
			covered:  []DateRange{{StartTS: 100, EndTS: 200}},
			reqStart: 50,
			reqEnd:   250,
			expected: []DateRange{
				{StartTS: 50, EndTS: 99},
				{StartTS: 201, EndTS: 250},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetUnscannedRanges(tt.covered, tt.reqStart, tt.reqEnd)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("GetUnscannedRanges() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestMergeRanges(t *testing.T) {
	tests := []struct {
		name     string
		covered  []DateRange
		newRange DateRange
		expected []DateRange
	}{
		{
			name:     "merge non-overlapping adjacent ranges",
			covered:  []DateRange{{StartTS: 100, EndTS: 200}},
			newRange: DateRange{StartTS: 50, EndTS: 99},
			expected: []DateRange{{StartTS: 50, EndTS: 200}},
		},
		{
			name:     "merge overlapping ranges",
			covered:  []DateRange{{StartTS: 100, EndTS: 200}},
			newRange: DateRange{StartTS: 150, EndTS: 250},
			expected: []DateRange{{StartTS: 100, EndTS: 250}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeRanges(tt.covered, tt.newRange)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("MergeRanges() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// Un mensaje sin multimedia pero con botón callback se representa con su
// propio tipo y nombre visible, conservando las etiquetas para la acción.
func TestBuildScanItemCallbackOnly(t *testing.T) {
	msg := &tg.Message{ID: 25, Date: 1700000000, Message: "  Publicación bloqueada\nmás texto"}
	labels := []string{"Desbloquear Programa", "Estado"}

	item := buildScanItem(-100123, "Canal", msg, nil, labels, "2023-11-14 22:13:20")
	if item.Kind != string(downloader.KindCallback) {
		t.Fatalf("Kind = %q, want %q", item.Kind, downloader.KindCallback)
	}
	if item.FileName != "Publicación bloqueada" {
		t.Fatalf("FileName = %q, want Publicación bloqueada", item.FileName)
	}
	if !reflect.DeepEqual(item.CallbackButtons, labels) {
		t.Fatalf("CallbackButtons = %v, want %v", item.CallbackButtons, labels)
	}
	if item.FileSize != 0 || item.MessageID != 25 || item.Date != 1700000000 {
		t.Fatalf("metadatos inesperados: %+v", item)
	}

	// Sin texto en el mensaje, el nombre visible sale de la primera etiqueta.
	empty := &tg.Message{ID: 26}
	labeled := buildScanItem(-100123, "Canal", empty, nil, labels, "")
	if labeled.FileName != "Desbloquear Programa" {
		t.Fatalf("FileName sin texto = %q, want la etiqueta del botón", labeled.FileName)
	}
	if fallback := callbackDisplayName(&tg.Message{ID: 27}, nil); fallback != "callback_27" {
		t.Fatalf("nombre de respaldo = %q, want callback_27", fallback)
	}
}

// Un mensaje con multimedia y botón conserva su tipo de archivo y añade las
// etiquetas callback sin perder los datos del archivo.
func TestBuildScanItemMediaWithCallbackButtons(t *testing.T) {
	msg := &tg.Message{ID: 30, Date: 1700000030, Message: "Video"}
	media := &downloader.MediaInfo{
		FileName:         "clip.mp4",
		OriginalFileName: "original.mp4",
		Kind:             downloader.KindVideo,
		FileSize:         4096,
	}
	item := buildScanItem(-100123, "Canal", msg, media, []string{"Desbloquear"}, "2023-11-14 22:13:50")
	if item.Kind != string(downloader.KindVideo) || item.FileName != "clip.mp4" || item.OriginalFileName != "original.mp4" || item.FileSize != 4096 {
		t.Fatalf("elemento multimedia inesperado: %+v", item)
	}
	if !reflect.DeepEqual(item.CallbackButtons, []string{"Desbloquear"}) {
		t.Fatalf("CallbackButtons = %v", item.CallbackButtons)
	}
}
