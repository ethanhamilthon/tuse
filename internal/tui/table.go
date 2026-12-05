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
	runs := make([][][]span, len(rows))
	var widths []int
	for r, row := range rows {
		style := m.base
		if r == 0 {
			style = m.strong.Bold(true)
		}
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			runs[r] = append(runs[r], m.inline(cell, style))
			widths[i] = max(widths[i], spansWidth(runs[r][i]))
		}
	}
	fit(widths, m.width-3*(len(widths)-1))
	var out []line
	for r := range rows {
		out = append(out, m.tableRow(runs[r], widths)...)
		if r == 0 {
			rule := make([]string, len(widths))
			for i, w := range widths {
				rule[i] = strings.Repeat("─", w)
			}
			out = append(out, line{text: strings.Join(rule, "─┼─"), style: m.quote})
		}
	}
	return out
}

func (m md) tableRow(row [][]span, widths []int) []line {
	wrapped := make([][]line, len(widths))
	height := 1
	for i, w := range widths {
		if i < len(row) {
			wrapped[i] = wrapRuns(row[i], w)
		}
		height = max(height, len(wrapped[i]))
	}
	out := make([]line, height)
	for k := range out {
		var spans []span
		for i, w := range widths {
			if i > 0 {
				spans = append(spans, span{" │ ", m.quote})
			}
			var cell []span
			if k < len(wrapped[i]) {
				cell = lineSpans(wrapped[i][k])
			}
			spans = append(spans, cell...)
			spans = append(spans, span{strings.Repeat(" ", max(0, w-spansWidth(cell))), m.base})
		}
		out[k].spans = spans
	}
	return out
}

func fit(widths []int, avail int) {
	total := 0
	for _, w := range widths {
		total += w
	}
	for ; total > avail; total-- {
		widest := 0
		for i, w := range widths {
			if w > widths[widest] {
				widest = i
			}
		}
		if widths[widest] <= 1 {
			return
		}
		widths[widest]--
	}
}

func lineSpans(l line) []span {
	if l.spans != nil {
		return l.spans
	}
	return []span{{l.text, l.style}}
}

func spansWidth(spans []span) int {
	n := 0
	for _, s := range spans {
		n += displaywidth.String(s.text)
	}
	return n
}
