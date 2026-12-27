package server

import "testing"

func TestParseUserbotDownloadCount(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
		ok   bool
	}{
		{"default", nil, 1, true},
		{"single", []string{"2"}, 2, true},
		{"max", []string{"100"}, 100, true},
		{"zero", []string{"0"}, 0, false},
		{"negative", []string{"-1"}, 0, false},
		{"too large", []string{"101"}, 0, false},
		{"not a number", []string{"abc"}, 0, false},
		{"too many arguments", []string{"2", "3"}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseUserbotDownloadCount(tt.args)
			if tt.ok {
				if err != nil {
					t.Fatalf("parseUserbotDownloadCount(%v) unexpected error: %v", tt.args, err)
				}
				if got != tt.want {
					t.Fatalf("parseUserbotDownloadCount(%v) = %d, want %d", tt.args, got, tt.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("parseUserbotDownloadCount(%v) = %d, want error", tt.args, got)
			}
		})
	}
}
