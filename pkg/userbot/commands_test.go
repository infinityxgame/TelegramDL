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

func TestParseDeleteRange(t *testing.T) {
	tests := []struct {
		input string
		start int
		end int
		ok bool
	}{
		{"3", 3, 3, true},
		{"1-10", 1, 10, true},
		{"10-10", 10, 10, true},
		{"0", 0, 0, false},
		{"1-0", 0, 0, false},
		{"10-1", 0, 0, false},
		{"1-", 0, 0, false},
		{"-2", 0, 0, false},
		{"1-2-3", 0, 0, false},
		{"abc", 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			start, end, ok := ParseDeleteRange(tt.input)
			if start != tt.start || end != tt.end || ok != tt.ok {
				t.Fatalf("ParseDeleteRange(%q) = (%d, %d, %v), want (%d, %d, %v)", tt.input, start, end, ok, tt.start, tt.end, tt.ok)
			}
		})
	}
}
