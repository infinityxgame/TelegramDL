package server

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"tgdown/pkg/config"
	"tgdown/pkg/i18n"
	"tgdown/pkg/notifier"
)

var botSpeedArgumentPattern = regexp.MustCompile(`(?i)^([0-9]+(?:\.[0-9]+)?)\s*(B|KB|MB|GB)$`)

// parseBotSpeedArgument interpreta el formato del comando /speed.
// El cero sin unidad desactiva el límite; los valores positivos requieren unidad.
func parseBotSpeedArgument(raw string) (config.SpeedLimit, error) {
	raw = strings.TrimSpace(raw)
	if raw == "0" {
		return config.SpeedLimit{Value: 0, Unit: "MB"}, nil
	}

	parts := botSpeedArgumentPattern.FindStringSubmatch(raw)
	if len(parts) != 3 {
		return config.SpeedLimit{}, fmt.Errorf("invalid speed limit")
	}

	value, err := strconv.ParseFloat(parts[1], 64)
	if err != nil || value <= 0 {
		return config.SpeedLimit{}, fmt.Errorf("invalid speed limit")
	}

	return config.SpeedLimit{Value: value, Unit: strings.ToUpper(parts[2])}, nil
}

func formatBotSpeedLimit(limit config.SpeedLimit) string {
	if limit.Value <= 0 {
		return i18n.T("notifier.botSpeedUnlimited")
	}
	return fmt.Sprintf("%g %s/s", limit.Value, strings.ToUpper(limit.Unit))
}

func (s *Server) handleBotSpeedCommand(ctx context.Context, n *notifier.Notifier, args []string) {
	if len(args) == 0 {
		s.mu.RLock()
		current := s.config.SpeedLimit
		s.mu.RUnlock()
		n.SendMessage(ctx, i18n.T("notifier.botSpeedCurrent", formatBotSpeedLimit(current)))
		return
	}

	if len(args) != 1 {
		n.SendMessage(ctx, i18n.T("notifier.botSpeedUsage"))
		return
	}

	requested, err := parseBotSpeedArgument(args[0])
	if err != nil {
		n.SendMessage(ctx, i18n.T("notifier.botSpeedUsage"))
		return
	}

	s.mu.Lock()
	next := s.config
	if requested.Value == 0 {
		requested.Unit = next.SpeedLimit.Unit
		if requested.Unit == "" {
			requested.Unit = "MB"
		}
	}
	next.SpeedLimit = requested
	next = config.NormalizeConfig(next)

	if s.storage == nil {
		s.mu.Unlock()
		n.SendMessage(ctx, i18n.T("notifier.botSpeedSaveError"))
		return
	}
	if err := s.storage.SaveConfig(next); err != nil {
		s.mu.Unlock()
		n.SendMessage(ctx, i18n.T("notifier.botSpeedSaveError"))
		return
	}
	s.config = next
	s.mu.Unlock()

	if s.downloader != nil {
		s.downloader.UpdateConfig(next)
	}
	s.broadcastState()
	n.SendMessage(ctx, i18n.T("notifier.botSpeedUpdated", formatBotSpeedLimit(next.SpeedLimit)))
}
