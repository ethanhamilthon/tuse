package tui

import (
	"regexp"
	"strings"

	"github.com/clipperhouse/displaywidth"
)

var tableRule = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)

func tableLen(src []string) int {
	if len(src) < 2 || !strings.Contains(src[0], "|") || !tableRule.MatchString(src[1]) {
		return 0
	}
	n := 2
	for n < len(src) && strings.Contains(src[n], "|") {
		n++
	}
	return n
}

func cells(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(strings.TrimPrefix(raw, "|"), "|")
	parts := strings.Split(raw, "|")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return parts
}

func (m md) table(src []string) []line {
	rows := [][]string{cells(src[0])}
	for _, raw := range src[2:] {
		rows = append(rows, cells(raw))
	}
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], displaywidth.String(cell))
		}
	}
	var out []line
	for r, row := range rows {
		parts := make([]string, len(widths))
		for i, w := range widths {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			parts[i] = cell + strings.Repeat(" ", w-displaywidth.String(cell))
		}
		style := m.base
		if r == 0 {
			style = m.strong.Bold(true)
		}
		out = append(out, wrapRuns([]span{{strings.Join(parts, " │ "), style}}, m.width)...)
		if r == 0 {
			rule := make([]string, len(widths))
			for i, w := range widths {
				rule[i] = strings.Repeat("─", w)
			}
			out = append(out, wrapRuns([]span{{strings.Join(rule, "─┼─"), m.quote}}, m.width)...)
		}
	}
	return out
}
