package server

import (
	"context"
	"reflect"
	"testing"
)

func TestParseFileProtocolURLs(t *testing.T) {
	tests := []struct {
		name        string
		raw         string
		wantTargets []string
		wantOK      bool
	}{
		{
			name:        "raw private link",
			raw:         "telegramdl://file=https://t.me/c/123/456",
			wantTargets: []string{"https://t.me/c/123/456"},
			wantOK:      true,
		},
		{
			name:        "encoded link with query",
			raw:         "telegramdl://file=https%3A%2F%2Ft.me%2Fc%2F123%2F456%3Fsingle",
			wantTargets: []string{"https://t.me/c/123/456?single"},
			wantOK:      true,
		},
		{
			name:        "raw link keeps query",
			raw:         "telegramdl://file=https://t.me/c/123/456?comment=7",
			wantTargets: []string{"https://t.me/c/123/456?comment=7"},
			wantOK:      true,
		},
		{
			name:        "raw multiple links",
			raw:         "telegramdl://file=https://t.me/c/123/10,https://t.me/c/123/11",
			wantTargets: []string{"https://t.me/c/123/10", "https://t.me/c/123/11"},
			wantOK:      true,
		},
		{
			name: "encoded multiple links",
			raw: "telegramdl://file=" +
				"https%3A%2F%2Ft.me%2Fc%2F123%2F10%3Fsingle," +
				"https%3A%2F%2Ft.me%2Fc%2F123%2F11%3Fsingle",
			wantTargets: []string{
				"https://t.me/c/123/10?single",
				"https://t.me/c/123/11?single",
			},
			wantOK: true,
		},
		{
			name:        "query form",
			raw:         "telegramdl://file?url=https%3A%2F%2Ft.me%2Fchannel%2F10",
			wantTargets: []string{"https://t.me/channel/10"},
			wantOK:      true,
		},
		{
			name: "query form repeated links",
			raw: "telegramdl://file?url=https%3A%2F%2Ft.me%2Fchannel%2F10" +
				"&url=https%3A%2F%2Ft.me%2Fchannel%2F11",
			wantTargets: []string{"https://t.me/channel/10", "https://t.me/channel/11"},
			wantOK:      true,
		},
		{
			name:        "slash form",
			raw:         "telegramdl://file/https://t.me/channel/11",
			wantTargets: []string{"https://t.me/channel/11"},
			wantOK:      true,
		},
		{
			name:        "case insensitive and whitespace",
			raw:         "  TelegramDL://FILE=https%3A%2F%2Ft.me%2Fchannel%2F12  ",
			wantTargets: []string{"https://t.me/channel/12"},
			wantOK:      true,
		},
		{
			name:        "angle brackets",
			raw:         "telegramdl://file=<https://t.me/channel/13>",
			wantTargets: []string{"https://t.me/channel/13"},
			wantOK:      true,
		},
		{
			name:        "angle brackets multiple links",
			raw:         "telegramdl://file=<https://t.me/channel/13,https://t.me/channel/14>",
			wantTargets: []string{"https://t.me/channel/13", "https://t.me/channel/14"},
			wantOK:      true,
		},
		{
			name:        "trailing comma ignored",
			raw:         "telegramdl://file=https%3A%2F%2Ft.me%2Fchannel%2F15,",
			wantTargets: []string{"https://t.me/channel/15"},
			wantOK:      true,
		},
		{
			name:        "missing target",
			raw:         "telegramdl://file=",
			wantTargets: nil,
			wantOK:      true,
		},
		{
			name:        "nested protocol rejected",
			raw:         "telegramdl://file=telegramdl%3A%2F%2Ffile%3Dhttps%253A%252F%252Ft.me%252Fc%252F1%252F2",
			wantTargets: nil,
			wantOK:      true,
		},
		{
			name:        "proxy URL not file protocol",
			raw:         "telegramdl://socks?server=1.2.3.4&port=1080",
			wantTargets: nil,
			wantOK:      false,
		},
		{
			name:        "similar host not file protocol",
			raw:         "telegramdl://files?server=1.2.3.4",
			wantTargets: nil,
			wantOK:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTargets, gotOK := parseFileProtocolURLs(tt.raw)
			if gotOK != tt.wantOK {
				t.Fatalf("parseFileProtocolURLs(%q) ok = %v, want %v", tt.raw, gotOK, tt.wantOK)
			}
			if !reflect.DeepEqual(gotTargets, tt.wantTargets) {
				t.Fatalf("parseFileProtocolURLs(%q) targets = %q, want %q", tt.raw, gotTargets, tt.wantTargets)
			}
		})
	}
}

func TestEnqueueURLRejectsFileProtocolWithoutTarget(t *testing.T) {
	s := &Server{}
	err := s.enqueueURL(context.Background(), "telegramdl://file=", false)
	if err == nil || err.Error() != "invalid file URL" {
		t.Fatalf("enqueueURL error = %v, want invalid file URL", err)
	}
}
