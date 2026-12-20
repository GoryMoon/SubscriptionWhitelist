package conv

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

func BoolInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

func ParseIntDefault(raw string, fallback int) int {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	v, err := strconv.Atoi(trimmed)
	if err != nil {
		return fallback
	}

	return v
}

func ParseNonZeroInt(raw string) bool {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	return err == nil && v != 0
}

func OptionalString(s string, maxBytes int) *string {
	trimmed := strings.TrimSpace(s)
	if maxBytes > 0 && len(trimmed) > maxBytes {
		end := maxBytes
		for end > 0 && !utf8.RuneStart(trimmed[end]) {
			end--
		}
		trimmed = trimmed[:end]
	}
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
