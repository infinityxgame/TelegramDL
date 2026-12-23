package thumbnail

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"tgdown/pkg/storage"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		kind     string
		fileName string
		want     MediaType
		ok       bool
	}{
		{"video", "clip.bin", MediaVideo, true},
		{"photo", "image.bin", MediaPhoto, true},
		{"song", "track.bin", MediaAudio, true},
		{"", "movie.MKV", MediaVideo, true},
		{"", "photo.jpeg", MediaPhoto, true},
		{"", "song.flac", MediaAudio, true},
		{"file", "archive.zip", "", false},
		{"sticker", "sticker.webp", "", false},
		{"sticker", "sticker.webm", "", false},
	}
	for _, tc := range tests {
		got, ok := Classify(tc.kind, tc.fileName)
		if got != tc.want || ok != tc.ok {
			t.Errorf("Classify(%q, %q) = (%q, %v), want (%q, %v)",
				tc.kind, tc.fileName, got, ok, tc.want, tc.ok)
		}
	}
}

func newTestItem(t *testing.T, name, kind string) (storage.DownloadItem, string) {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(root, name)
	if err := os.WriteFile(source, []byte("media-bytes"), 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
	item := storage.DownloadItem{
		ID:       "item-1",
		FileName: name,
		FilePath: source,
		Kind:     kind,
		Status:   "completed",
	}
	return item, root
}

func TestResolveCachesGeneratedThumbnail(t *testing.T) {
	item, root := newTestItem(t, "clip.mp4", "video")
	manager := NewManager(t.TempDir())
	runs := 0
	manager.lookPath = func(string) (string, error) { return "ffmpeg", nil }
	manager.run = func(_ context.Context, _ string, args []string) error {
		runs++
		output := args[len(args)-1]
		return os.WriteFile(output, []byte("jpeg-preview"), 0o600)
	}

	path, outcome, err := manager.Resolve(context.Background(), item, root)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome != OutcomeReady || path == "" {
		t.Fatalf("first Resolve = (%q, %v), want ready path", path, outcome)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "jpeg-preview" {
		t.Fatalf("cached thumbnail = %q, %v", data, err)
	}
	if runs != 1 {
		t.Fatalf("ffmpeg runs = %d, want 1", runs)
	}

	againPath, againOutcome, err := manager.Resolve(context.Background(), item, root)
	if err != nil {
		t.Fatalf("second Resolve: %v", err)
	}
	if againOutcome != OutcomeReady || againPath != path {
		t.Fatalf("second Resolve = (%q, %v), want cached path", againPath, againOutcome)
	}
	if runs != 1 {
		t.Fatalf("ffmpeg ran again on cached thumbnail: %d", runs)
	}
}

func TestResolveMarksAudioWithoutCoverAsUnavailable(t *testing.T) {
	item, root := newTestItem(t, "track.mp3", "song")
	cacheDir := t.TempDir()
	manager := NewManager(cacheDir)
	runs := 0
	manager.lookPath = func(string) (string, error) { return "ffmpeg", nil }
	manager.run = func(context.Context, string, []string) error {
		runs++
		return errors.New("output file does not contain any stream")
	}

	for attempt := 0; attempt < 2; attempt++ {
		_, outcome, err := manager.Resolve(context.Background(), item, root)
		if err != nil {
			t.Fatalf("Resolve attempt %d: %v", attempt, err)
		}
		if outcome != OutcomeNone {
			t.Fatalf("attempt %d outcome = %v, want none", attempt, outcome)
		}
	}
	if runs != 1 {
		t.Fatalf("ffmpeg runs = %d, want 1 due to negative marker", runs)
	}
	markers, err := filepath.Glob(filepath.Join(cacheDir, "*.none"))
	if err != nil || len(markers) != 1 {
		t.Fatalf("negative markers = %v, %v", markers, err)
	}
}

func TestResolveRejectsUntrustedPath(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.mp4")
	if err := os.WriteFile(outside, []byte("media-bytes"), 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
	item := storage.DownloadItem{
		ID:       "outside-1",
		FileName: "expected.mp4",
		FilePath: outside,
		Kind:     "video",
	}
	manager := NewManager(t.TempDir())
	manager.lookPath = func(string) (string, error) { return "ffmpeg", nil }
	called := false
	manager.run = func(context.Context, string, []string) error {
		called = true
		return nil
	}

	_, outcome, err := manager.Resolve(context.Background(), item, root)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome != OutcomeNone || called {
		t.Fatalf("Resolve = %v, called=%v, want none without running ffmpeg", outcome, called)
	}
}

func TestResolveReportsMissingFFmpeg(t *testing.T) {
	item, root := newTestItem(t, "photo.jpg", "photo")
	manager := NewManager(t.TempDir())
	manager.lookPath = func(string) (string, error) { return "", errors.New("not found") }

	_, outcome, err := manager.Resolve(context.Background(), item, root)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome != OutcomeFFmpegMissing {
		t.Fatalf("outcome = %v, want OutcomeFFmpegMissing", outcome)
	}
}
