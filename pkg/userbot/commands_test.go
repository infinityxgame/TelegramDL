package userbot

import (
	"reflect"
	"testing"
)

func TestParseCommand(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		ok   bool
	}{
		{"basic", "-status", "status", true},
		{"storage", "-storage", "storage", true},
		{"speed args", "-speed 5MB", "speed", true},
		{"speed multiple args parsed for validation", "-speed 5 MB", "speed", true},
		{"skip", "-skip", "skip", true},
		{"cancel alias", "-cancel_all", "cancel_all", true},
		{"leading whitespace", "  \n -start", "start", true},
		{"arguments disallowed", "-status now", "", false},
		{"embedded mention", "yo descargo usando -download", "", false},
		{"unknown", "-cualquiercosa", "", false},
		{"history default page", "-history", "history", true},
		{"history page two", "-history 2", "history", true},
		{"history invalid argument still parsed", "-history abc", "history", true},
		{"download without args", "-download", "download", true},
		{"download count", "-download 5", "download", true},
		{"download invalid argument still parsed", "-download abc", "download", true},
		{"info", "-info", "info", true},
		{"info with arguments disallowed", "-info 2", "", false},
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

func TestParseCommandQuotedArgs(t *testing.T) {
	got, ok := ParseCommand(`-download 2 -o -n "Temporada 1"`)
	if !ok {
		t.Fatal("ParseCommand() did not recognize quoted download args")
	}
	want := []string{"2", "-o", "-n", "Temporada 1"}
	if !reflect.DeepEqual(got.Args, want) {
		t.Fatalf("ParseCommand() args = %#v, want %#v", got.Args, want)
	}
}
