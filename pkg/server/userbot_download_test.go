package server

import "testing"

func TestParseUserbotDownloadOptions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want userbotDownloadOptions
		ok   bool
	}{
		{"default", nil, userbotDownloadOptions{Count: 1}, true},
		{"single", []string{"2"}, userbotDownloadOptions{Count: 2}, true},
		{"original flag after count", []string{"2", "O"}, userbotDownloadOptions{Count: 2, OriginalNames: true}, true},
		{"short original flag", []string{"2", "-o"}, userbotDownloadOptions{Count: 2, OriginalNames: true}, true},
		{"original flag before count", []string{"-o", "2"}, userbotDownloadOptions{Count: 2, OriginalNames: true}, true},
		{"original flag without count", []string{"O"}, userbotDownloadOptions{Count: 1, OriginalNames: true}, true},
		{"long original flag", []string{"2", "--original"}, userbotDownloadOptions{Count: 2, OriginalNames: true}, true},
		{"custom name quoted", []string{"2", "-n", "Mi Pelicula"}, userbotDownloadOptions{Count: 2, CustomName: "Mi Pelicula"}, true},
		{"custom name unquoted words", []string{"2", "-n", "Mi", "Pelicula"}, userbotDownloadOptions{Count: 2, CustomName: "Mi Pelicula"}, true},
		{"custom name before count", []string{"-n", "Mi", "Pelicula", "3"}, userbotDownloadOptions{Count: 3, CustomName: "Mi Pelicula"}, true},
		{"custom name with original", []string{"2", "-o", "-n", "Temporada 1"}, userbotDownloadOptions{Count: 2, OriginalNames: true, CustomName: "Temporada 1"}, true},
		{"inline custom name", []string{"2", "-n=Temporada 1"}, userbotDownloadOptions{Count: 2, CustomName: "Temporada 1"}, true},
		{"custom name without count", []string{"-n", "Mi Pelicula"}, userbotDownloadOptions{Count: 1, CustomName: "Mi Pelicula"}, true},
		{"max", []string{"100"}, userbotDownloadOptions{Count: 100}, true},
		{"zero", []string{"0"}, userbotDownloadOptions{}, false},
		{"negative", []string{"-1"}, userbotDownloadOptions{}, false},
		{"too large", []string{"101"}, userbotDownloadOptions{}, false},
		{"not a number", []string{"abc"}, userbotDownloadOptions{}, false},
		{"too many arguments", []string{"2", "3"}, userbotDownloadOptions{}, false},
		{"custom name missing", []string{"2", "-n"}, userbotDownloadOptions{}, false},
		{"custom name missing before flag", []string{"2", "-n", "-o"}, userbotDownloadOptions{}, false},
		{"empty inline custom name", []string{"2", "-n="}, userbotDownloadOptions{}, false},
		{"duplicate custom name", []string{"2", "-n", "A", "-n", "B"}, userbotDownloadOptions{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseUserbotDownloadOptions(tt.args)
			if tt.ok {
				if err != nil {
					t.Fatalf("parseUserbotDownloadOptions(%v) unexpected error: %v", tt.args, err)
				}
				if got != tt.want {
					t.Fatalf("parseUserbotDownloadOptions(%v) = %+v, want %+v", tt.args, got, tt.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("parseUserbotDownloadOptions(%v) = %+v, want error", tt.args, got)
			}
		})
	}
}

func TestBuildUserbotCustomFileName(t *testing.T) {
	tests := []struct {
		name       string
		customName string
		sourceName string
		index      int
		total      int
		want       string
	}{
		{"single", "Mi Pelicula", "original.mp4", 1, 1, "Mi Pelicula.mp4"},
		{"multiple first", "Mi Pelicula", "original.mp4", 1, 2, "Mi Pelicula (1).mp4"},
		{"multiple second", "Mi Pelicula", "original.mp4", 2, 2, "Mi Pelicula (2).mp4"},
		{"keeps same extension", "Mi Pelicula.mp4", "original.mp4", 1, 1, "Mi Pelicula.mp4"},
		{"keeps other extension", "Mi.Pelicula", "original.mp4", 1, 1, "Mi.Pelicula.mp4"},
		{"sanitizes invalid chars", "a/b:c", "original.mkv", 1, 1, "a_b_c.mkv"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildUserbotCustomFileName(tt.customName, tt.sourceName, tt.index, tt.total)
			if got != tt.want {
				t.Fatalf("buildUserbotCustomFileName(%q, %q, %d, %d) = %q, want %q", tt.customName, tt.sourceName, tt.index, tt.total, got, tt.want)
			}
		})
	}
}
