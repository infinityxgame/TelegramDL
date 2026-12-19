package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"tgdown/pkg/storage"
)

func TestPhoneBoxStatusKeepsActiveDownloadsFirstAndBounded(t *testing.T) {
	var list []storage.DownloadItem
	for i := 0; i < 400; i++ {
		list = append(list, storage.DownloadItem{ID: fmt.Sprint("q", i), FileName: strings.Repeat("ñ", 500), Status: "queued", Speed: "9 MB/s"})
	}
	list = append(list, storage.DownloadItem{ID: "p", Status: "paused"})
	list = append(list, storage.DownloadItem{ID: "now", FileName: "video.mkv", FilePath: "C:/private/video.mkv", Status: "downloading", Progress: 41.26, Speed: "3 MB/s", ETA: "10 s"})
	for i := 0; i < 50; i++ {
		list = append(list, storage.DownloadItem{ID: fmt.Sprint("h", i), Status: "completed"})
	}

	st := buildPhoneBoxStatus(list)
	if st.Active != 1 || st.Queued != 400 || st.Paused != 1 {
		t.Errorf("counts = %d/%d/%d", st.Active, st.Queued, st.Paused)
	}
	if st.Items[0].ID != "now" || st.Items[0].Progress != 41.3 || st.Items[0].Speed != "3 MB/s" {
		t.Errorf("first item = %+v", st.Items[0])
	}
	if len(st.Items) != phoneBoxPendingItems+phoneBoxHistoryItems {
		t.Errorf("items = %d", len(st.Items))
	}
	if st.Items[1].Speed != "" {
		t.Error("a queued download must not show an old speed")
	}
	data, err := json.Marshal(st)
	if err != nil || len(data) > 60*1024 {
		t.Errorf("size = %d, err = %v", len(data), err)
	}
	if strings.Contains(string(data), "private") {
		t.Error("the path on this computer must not be sent")
	}
}

func TestPhoneBoxStatusIsAnEmptyListWithoutDownloads(t *testing.T) {
	data, err := json.Marshal(buildPhoneBoxStatus(nil))
	if err != nil || !strings.Contains(string(data), `"items":[]`) {
		t.Errorf("%s (%v)", data, err)
	}
}
