package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/clipperhouse/displaywidth"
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

func (a *app) footer(width int) string {
	u := a.session
	hit := "h—"
	if !u.CacheUnknown && u.In > 0 {
		hit = fmt.Sprintf("h%.0f%%", 100*float64(u.Cached)/float64(u.In))
	}
	right := a.status
	for _, field := range []string{" · c" + compactTokens(a.contextTokens), " ↑" + compactTokens(u.In), " ↓" + compactTokens(u.Out), " " + hit} {
		if displaywidth.String(right+field) > width {
			break
		}
		right += field
	}
	return right
}
