package userbot

import "testing"

func TestParseCommand(t *testing.T) {
	tests := []struct {
		name string
		in string
		want string
		ok bool
	}{
		{"basic", "-status", "status", true},
		{"speed args", "-speed 5MB", "speed", true},
		{"speed multiple args parsed for validation", "-speed 5 MB", "speed", true},
		{"skip", "-skip", "skip", true},
		{"cancel alias", "-cancel_all", "cancel_all", true},
		{"leading whitespace", "  \n -start", "start", true},
		{"arguments disallowed", "-status now", "", false},
		{"embedded mention", "yo descargo usando -download", "", false},
		{"unknown", "-cualquiercosa", "", false},
		{"history", "-history", "history", true},
		{"history page", "-history 2", "history", true},
		{"delete item", "-delete 3", "delete", true},
		{"punctuation", "-download,", "", false},
		{"empty", "   ", "", false},
		{"not a command", "status", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseCommand(tt.in)
			if ok != tt.ok || (ok && got.Name != tt.want) {
				t.Fatalf("ParseCommand(%q) = (%+v, %v), want name %q, ok %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}
