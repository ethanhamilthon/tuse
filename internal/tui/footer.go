package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/clipperhouse/displaywidth"
	"tusev3/internal/entities"
)

func compactTokens(n int64) string {
	scale, suffix := int64(1000), "k"
	if n < scale {
		return strconv.FormatInt(n, 10)
	}
	if n >= 1000000 {
		scale, suffix = 1000000, "m"
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/float64(scale)), ".0") + suffix
}

func usageFields(u entities.Usage) []string {
	hit := "h—"
	if !u.CacheUnknown && u.In > 0 {
		hit = fmt.Sprintf("h%.0f%%", 100*float64(u.Cached)/float64(u.In))
	}
	return []string{" ↑" + compactTokens(u.In), " ↓" + compactTokens(u.Out), " " + hit}
}

func (a *app) footer(width int) string {
	right := a.status
	for _, field := range append([]string{" · c" + compactTokens(a.contextTokens)}, usageFields(a.session)...) {
		if displaywidth.String(right+field) > width {
			break
		}
		right += field
	}
	return right
}
