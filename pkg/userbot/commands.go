// Package userbot contains the command parsing and MTProto message handling
// used by TelegramDL's optional userbot. It is intentionally independent from
// the Bot API notification listener.
package userbot

import (
	"strconv"
	"strings"
)

// Command is a recognized userbot command and its arguments.
type Command struct {
	Name string
	Args []string
}

// commandSpecs is the allow-list. Commands are matched as complete first
// tokens; adding a command here is an explicit opt-in.
var commandSpecs = map[string]bool{
	"start":    false,
	"help":     false,
	"status":   false,
	"speed":    true,
	"skip":     false,
	"pause":    false,
	"cancel":   false,
	"cancelall": false,
	"cancel_all": false,
	"download": false,
	"history":  true,
	"delete":   true,
}

// ParseCommand recognizes only an allow-listed command at the beginning of a
// message. Leading whitespace is ignored. Unknown commands, mentions of a
// command in ordinary prose, and punctuation-attached command names are
// ignored. Args are preserved as whitespace-separated tokens.
func ParseCommand(message string) (Command, bool) {
	fields := strings.Fields(strings.TrimLeft(message, " \t\r\n"))
	if len(fields) == 0 {
		return Command{}, false
	}

	token := fields[0]
	if !strings.HasPrefix(token, "-") || len(token) < 2 {
		return Command{}, false
	}
	name := strings.TrimPrefix(token, "-")
	allowArgs, ok := commandSpecs[name]
	if !ok {
		return Command{}, false
	}
	if !allowArgs && len(fields) > 1 {
		return Command{}, false
	}

	return Command{Name: name, Args: append([]string(nil), fields[1:]...)}, true
}


// ParseDeleteRange parses a history index or an inclusive range such as "3-10".
// It rejects zero, malformed ranges, and descending ranges.
func ParseDeleteRange(value string) (start, end int, ok bool) {
	parts := strings.Split(value, "-")
	if len(parts) < 1 || len(parts) > 2 {
		return 0, 0, false
	}
	start, err := strconv.Atoi(parts[0])
	if err != nil || start < 1 {
		return 0, 0, false
	}
	end = start
	if len(parts) == 2 {
		end, err = strconv.Atoi(parts[1])
		if err != nil || end < start {
			return 0, 0, false
		}
	}
	return start, end, true
}
