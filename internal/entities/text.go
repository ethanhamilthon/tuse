package entities

import (
	"fmt"
	"strings"
)

func OneLine(s string) string {
	s = strings.TrimSpace(s)
	if first, _, ok := strings.Cut(s, "\n"); ok {
		return first + " ..."
	}
	return s
}

func Truncate(s string, limit int) string {
	if limit <= 0 || len(s) <= limit {
		return s
	}
	return strings.ToValidUTF8(s[:limit], "") + fmt.Sprintf("\n[output truncated: %d of %d bytes shown]\n", limit, len(s))
}

func Clip(s string, runes int) string {
	r := []rune(s)
	return string(r[:min(len(r), runes)])
}

func Lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
