package phonebox

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeBox struct {
	plugins string
	status  int
	posts   []string
	deletes int
}

func (f *fakeBox) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	switch {
	case req.URL.Path == "/api/plugins":
		_, _ = io.WriteString(w, f.plugins)
	case req.URL.Path == "/api/push/"+PushKey && req.Method == http.MethodPost:
		body, _ := io.ReadAll(req.Body)
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		f.posts = append(f.posts, string(body))
	case req.URL.Path == "/api/push/"+PushKey && req.Method == http.MethodDelete:
		f.deletes++
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func newReporter(t *testing.T, box *fakeBox, st *Status, errs *[]error) *Reporter {
	t.Helper()
	srv := httptest.NewServer(box)
	t.Cleanup(srv.Close)
	r := New(func() Status { return *st }, func(err error) { *errs = append(*errs, err) })
	r.baseURL = func() string { return srv.URL }
	return r
}

const pluginOn = `{"plugins":[{"id":"telegramdl","status":"on"}]}`

// Sin el plugin activado no puede salir ni un nombre de archivo.
func TestNothingIsSentWithoutTheEnabledPlugin(t *testing.T) {
	for _, plugins := range []string{
		`{"plugins":[]}`,
		`{"plugins":[{"id":"telegramdl","status":"off"}]}`,
		`{"plugins":[{"id":"telegramdl","status":"changed"}]}`,
		`{"plugins":[{"id":"other","status":"on"}]}`,
		`not json`,
	} {
		box := &fakeBox{plugins: plugins}
		var errs []error
		r := newReporter(t, box, &Status{Items: []Item{{Name: "secret.mkv"}}}, &errs)
		r.step(time.Now())
		if len(box.posts) != 0 || len(errs) != 0 {
			t.Errorf("%s: posts=%v errs=%v", plugins, box.posts, errs)
		}
	}
}

func TestSendsChangesAndHeartbeats(t *testing.T) {
	box := &fakeBox{plugins: pluginOn}
	var errs []error
	st := &Status{Schema: 1, Active: 1, Items: []Item{{ID: "a", Name: "video.mkv", Status: "downloading", Progress: 12.5}}}
	r := newReporter(t, box, st, &errs)
	now := time.Now()

	r.step(now)
	r.step(now.Add(2 * time.Second)) // igual: no se repite
	if len(box.posts) != 1 {
		t.Fatalf("posts = %d, want 1", len(box.posts))
	}
	var got Status
	if err := json.Unmarshal([]byte(box.posts[0]), &got); err != nil || got.Items[0].Name != "video.mkv" {
		t.Fatalf("body %q: %v", box.posts[0], err)
	}
	st.Items[0].Progress = 40
	r.step(now.Add(4 * time.Second))
	if len(box.posts) != 2 {
		t.Fatalf("a change was not sent: %d", len(box.posts))
	}
	r.step(now.Add(4*time.Second + heartbeat))
	if len(box.posts) != 3 {
		t.Fatalf("no heartbeat before the value expires: %d", len(box.posts))
	}
	if heartbeat+tickInterval >= valueTTL {
		t.Error("the value would expire between heartbeats")
	}
}

func TestSwitchingThePluginOffRemovesTheValue(t *testing.T) {
	box := &fakeBox{plugins: pluginOn}
	var errs []error
	r := newReporter(t, box, &Status{Schema: 1}, &errs)
	now := time.Now()
	r.step(now)
	box.plugins = `{"plugins":[{"id":"telegramdl","status":"off"}]}`
	r.step(now.Add(checkInterval))
	r.step(now.Add(2 * checkInterval))
	if box.deletes != 1 || len(box.posts) != 1 {
		t.Errorf("deletes=%d posts=%d, want 1 and 1", box.deletes, len(box.posts))
	}
}

func TestStopRemovesTheValue(t *testing.T) {
	box := &fakeBox{plugins: pluginOn}
	var errs []error
	r := newReporter(t, box, &Status{Schema: 1}, &errs)
	stop := make(chan struct{})
	close(stop)
	r.Run(stop)
	if len(box.posts) != 1 || box.deletes != 1 {
		t.Errorf("posts=%d deletes=%d, want 1 and 1", len(box.posts), box.deletes)
	}
}

func TestAFailureIsReportedOncePerStreak(t *testing.T) {
	box := &fakeBox{plugins: pluginOn, status: http.StatusBadRequest}
	var errs []error
	r := newReporter(t, box, &Status{Schema: 1}, &errs)
	now := time.Now()
	r.step(now)
	r.step(now.Add(tickInterval))
	if len(errs) != 1 {
		t.Errorf("errors = %d, want 1", len(errs))
	}
}
