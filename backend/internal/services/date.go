package services

import (
	"strings"
	"time"
)

func normalizeFlexibleDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	for _, layout := range []string{"2006-01-02", "02/01/2006"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed.Format("2006-01-02"), nil
		}
	}
	return "", validationError("data inválida (use YYYY-MM-DD ou DD/MM/AAAA)")
}
