// Package userbot contains the command parsing and MTProto message handling
// used by TelegramDL's optional userbot. It is intentionally independent from
// the Bot API notification listener.
package userbot

import (
	"strings"
	"unicode"
)

// Command is a recognized userbot command and its arguments.
type Command struct {
	Name string
	Args []string
}

// commandSpecs is the allow-list. Commands are matched as complete first
// tokens; adding a command here is an explicit opt-in.
var commandSpecs = map[string]bool{
	"start":      false,
	"help":       false,
	"status":     false,
	"storage":    false,
	"history":    true,
	"speed":      true,
	"skip":       false,
	"pause":      false,
	"cancel":     false,
	"cancelall":  false,
	"cancel_all": false,
	"download":   true,
	"info":       false,
}

// ParseCommand recognizes only an allow-listed command at the beginning of a
// message. Leading whitespace is ignored. Unknown commands, mentions of a
// command in ordinary prose, and punctuation-attached command names are
// ignored. Args are split by whitespace, with quotes grouping spaces.
func ParseCommand(message string) (Command, bool) {
	fields := splitCommandTokens(message)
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

// splitCommandTokens separa los argumentos respetando comillas simples y
// dobles para que un nombre con espacios llegue como un solo argumento.
func splitCommandTokens(input string) []string {
	var tokens []string
	var current strings.Builder
	inToken := false
	var quote rune
	for _, r := range input {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			inToken = true
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case unicode.IsSpace(r):
			if inToken {
				tokens = append(tokens, current.String())
				current.Reset()
				inToken = false
			}
		default:
			current.WriteRune(r)
			inToken = true
		}
	}
	if inToken {
		tokens = append(tokens, current.String())
	}
	return tokens
}
