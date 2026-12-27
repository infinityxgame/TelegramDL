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
		{"max", []string{"100"}, userbotDownloadOptions{Count: 100}, true},
		{"zero", []string{"0"}, userbotDownloadOptions{}, false},
		{"negative", []string{"-1"}, userbotDownloadOptions{}, false},
		{"too large", []string{"101"}, userbotDownloadOptions{}, false},
		{"not a number", []string{"abc"}, userbotDownloadOptions{}, false},
		{"too many arguments", []string{"2", "3"}, userbotDownloadOptions{}, false},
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
