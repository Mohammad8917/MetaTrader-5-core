// Package commands parses Telegram command payloads independently of transport.
package commands

import (
	"strings"
	"unicode"
)

// ReanalysisTarget extracts a known pair and an optional note. Pair matching
// is case-insensitive and returns the canonical spelling from pairs.
func ReanalysisTarget(payload string, pairs []string) (pair, note string) {
	payload = strings.TrimSpace(payload)
	first, rest := payload, ""
	if index := strings.IndexFunc(payload, unicode.IsSpace); index >= 0 {
		first, rest = payload[:index], payload[index:]
	}
	for _, candidate := range pairs {
		if strings.EqualFold(first, candidate) {
			return candidate, strings.TrimSpace(rest)
		}
	}
	if len(pairs) == 1 {
		return pairs[0], payload
	}
	return "", payload
}
