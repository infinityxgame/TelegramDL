package storage

import (
	"reflect"
	"testing"
)

// Guardar y recuperar el caché del escáner debe conservar los botones callback
// para poder mostrarlos y pulsarlos después.
func TestScannerCacheCallbackButtonsRoundTrip(t *testing.T) {
	st := newTestStorage(t)

	items := []ScanItem{
		{
			ID:              "scanner:-100123:10",
			ChatID:          -100123,
			ChatName:        "Canal",
			MessageID:       10,
			FileName:        "Publicación con botón",
			Kind:            "callback",
			Date:            1700000010,
			DateStr:         "2023-11-14 22:13:30",
			CallbackButtons: []string{"Desbloquear Programa", "Comprobar estado"},
		},
		{
			ID:              "scanner:-100123:11",
			ChatID:          -100123,
			ChatName:        "Canal",
			MessageID:       11,
			FileName:        "video.mp4",
			Kind:            "video",
			FileSize:        2048,
			FormattedSize:   "2 KB",
			Date:            1700000011,
			DateStr:         "2023-11-14 22:13:31",
			CallbackButtons: []string{"Desbloquear"},
		},
	}
	if err := st.SaveScannerCacheItems(items); err != nil {
		t.Fatalf("error guardando caché del escáner: %v", err)
	}

	loaded, ranges, err := st.GetScannerCache(-100123)
	if err != nil {
		t.Fatalf("error leyendo caché del escáner: %v", err)
	}
	if len(ranges) != 0 {
		t.Fatalf("no se esperaban rangos guardados: %v", ranges)
	}
	if len(loaded) != 2 {
		t.Fatalf("se esperaban 2 elementos, got %d", len(loaded))
	}

	byID := make(map[string]ScanItem, len(loaded))
	for _, item := range loaded {
		byID[item.ID] = item
	}
	callbackOnly, ok := byID["scanner:-100123:10"]
	if !ok {
		t.Fatal("falta el elemento con botón callback")
	}
	want := []string{"Desbloquear Programa", "Comprobar estado"}
	if !reflect.DeepEqual(callbackOnly.CallbackButtons, want) {
		t.Fatalf("botones callback = %v, want %v", callbackOnly.CallbackButtons, want)
	}
	if callbackOnly.Kind != "callback" || callbackOnly.FileName != "Publicación con botón" {
		t.Fatalf("elemento callback inesperado: %+v", callbackOnly)
	}
	mediaItem := byID["scanner:-100123:11"]
	if !reflect.DeepEqual(mediaItem.CallbackButtons, []string{"Desbloquear"}) {
		t.Fatalf("botones del elemento multimedia = %v", mediaItem.CallbackButtons)
	}
}

// Ambos prefijos de ID efímero deben reconocerse como efímeros, y un ID normal
// no debe confundirse con ellos.
func TestDownloadItemIsEphemeralPrefixes(t *testing.T) {
	cases := []struct {
		id   string
		want bool
	}{
		{id: EphemeralItemIDPrefix + "-100123:5", want: true},
		{id: CallbackEphemeralItemIDPrefix + "-100123:5", want: true},
		{id: "scanner:-100123:5", want: false},
	}
	for _, tc := range cases {
		item := &DownloadItem{ID: tc.id}
		if got := item.IsEphemeral(); got != tc.want {
			t.Fatalf("IsEphemeral(%q) = %v, want %v", tc.id, got, tc.want)
		}
	}
	var nilItem *DownloadItem
	if nilItem.IsEphemeral() {
		t.Fatal("un puntero nil no debe ser efímero")
	}
}
