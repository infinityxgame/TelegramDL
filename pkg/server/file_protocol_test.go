package server

import (
	"context"
	"testing"
)

func TestParseFileProtocolURL(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantTarget string
		wantOK     bool
	}{
		{
			name:       "raw private link",
			raw:        "telegramdl://file=https://t.me/c/123/456",
			wantTarget: "https://t.me/c/123/456",
			wantOK:     true,
		},
		{
			name:       "encoded link with query",
			raw:        "telegramdl://file=https%3A%2F%2Ft.me%2Fc%2F123%2F456%3Fsingle",
			wantTarget: "https://t.me/c/123/456?single",
			wantOK:     true,
		},
		{
			name:       "raw link keeps query",
			raw:        "telegramdl://file=https://t.me/c/123/456?comment=7",
			wantTarget: "https://t.me/c/123/456?comment=7",
			wantOK:     true,
		},
		{
			name:       "query form",
			raw:        "telegramdl://file?url=https%3A%2F%2Ft.me%2Fchannel%2F10",
			wantTarget: "https://t.me/channel/10",
			wantOK:     true,
		},
		{
			name:       "slash form",
			raw:        "telegramdl://file/https://t.me/channel/11",
			wantTarget: "https://t.me/channel/11",
			wantOK:     true,
		},
		{
			name:       "case insensitive and whitespace",
			raw:        "  TelegramDL://FILE=https%3A%2F%2Ft.me%2Fchannel%2F12  ",
			wantTarget: "https://t.me/channel/12",
			wantOK:     true,
		},
		{
			name:       "angle brackets",
			raw:        "telegramdl://file=<https://t.me/channel/13>",
			wantTarget: "https://t.me/channel/13",
			wantOK:     true,
		},
		{
			name:       "missing target",
			raw:        "telegramdl://file=",
			wantTarget: "",
			wantOK:     true,
		},
		{
			name:       "nested protocol rejected",
			raw:        "telegramdl://file=telegramdl%3A%2F%2Ffile%3Dhttps%253A%252F%252Ft.me%252Fc%252F1%252F2",
			wantTarget: "",
			wantOK:     true,
		},
		{
			name:       "proxy URL not file protocol",
			raw:        "telegramdl://socks?server=1.2.3.4&port=1080",
			wantTarget: "",
			wantOK:     false,
		},
		{
			name:       "similar host not file protocol",
			raw:        "telegramdl://files?server=1.2.3.4",
			wantTarget: "",
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTarget, gotOK := parseFileProtocolURL(tt.raw)
			if gotOK != tt.wantOK {
				t.Fatalf("parseFileProtocolURL(%q) ok = %v, want %v", tt.raw, gotOK, tt.wantOK)
			}
			if gotTarget != tt.wantTarget {
				t.Fatalf("parseFileProtocolURL(%q) target = %q, want %q", tt.raw, gotTarget, tt.wantTarget)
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
