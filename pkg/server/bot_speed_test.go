package server

import (
	"testing"

	"tgdown/pkg/config"
)

func TestParseBotSpeedArgument(t *testing.T) {
	tests := []struct {
		input string
		want  config.SpeedLimit
		valid bool
	}{
		{"250KB", config.SpeedLimit{Value: 250, Unit: "KB"}, true},
		{"250kb", config.SpeedLimit{Value: 250, Unit: "KB"}, true},
		{"10MB", config.SpeedLimit{Value: 10, Unit: "MB"}, true},
		{"1GB", config.SpeedLimit{Value: 1, Unit: "GB"}, true},
		{"512B", config.SpeedLimit{Value: 512, Unit: "B"}, true},
		{"1.5MB", config.SpeedLimit{Value: 1.5, Unit: "MB"}, true},
		{"0", config.SpeedLimit{Value: 0, Unit: "MB"}, true},
		{"", config.SpeedLimit{}, false},
		{"250", config.SpeedLimit{}, false},
		{"-1MB", config.SpeedLimit{}, false},
		{"0KB", config.SpeedLimit{}, false},
		{"2TB", config.SpeedLimit{}, false},
		{"abc", config.SpeedLimit{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseBotSpeedArgument(tt.input)
			if (err == nil) != tt.valid {
				t.Fatalf("parseBotSpeedArgument(%q) error = %v, want valid=%v", tt.input, err, tt.valid)
			}
			if tt.valid && got != tt.want {
				t.Fatalf("parseBotSpeedArgument(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}
