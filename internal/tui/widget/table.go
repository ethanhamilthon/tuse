package widget

import (
	"regexp"
	"strings"

	"tusev3/internal/tui/term"
)

const (
	cellSep  = " │ "
	ruleSep  = "─┼─"
	ruleChar = "─"
	pipe     = "|"
)

var tableRule = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)

func tableLen(src []string) int {
	if len(src) < 2 || !strings.Contains(src[0], pipe) || !tableRule.MatchString(src[1]) {
		return 0
	}
	n := 2
	for n < len(src) && strings.Contains(src[n], pipe) {
		n++
	}
	return n
}

func cells(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(strings.TrimPrefix(raw, pipe), pipe)
	parts := strings.Split(raw, pipe)
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return parts
}

func (m markdown) table(src []string) []term.Line {
	rows := [][]string{cells(src[0])}
	for _, raw := range src[2:] {
		rows = append(rows, cells(raw))
	}
	runs := make([][][]term.Span, len(rows))
	var widths []int
	for r, row := range rows {
		style := m.base
		if r == 0 {
			style = style.Bold(true)
		}
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			runs[r] = append(runs[r], m.inline(cell, style))
			widths[i] = max(widths[i], term.Line{Spans: runs[r][i]}.Width())
		}
	}
	fit(widths, m.width-term.Width(cellSep)*(len(widths)-1))
	var out []term.Line
	for r := range rows {
		out = append(out, m.tableRow(runs[r], widths)...)
		if r == 0 {
			rule := make([]string, len(widths))
			for i, w := range widths {
				rule[i] = strings.Repeat(ruleChar, w)
			}
			out = append(out, term.Plain(strings.Join(rule, ruleSep), m.theme.Quote))
		}
	}
	return out
}

func (m markdown) tableRow(row [][]term.Span, widths []int) []term.Line {
	wrapped := make([][]term.Line, len(widths))
	height := 1
	for i, w := range widths {
		if i < len(row) {
			wrapped[i] = term.WrapSpans(row[i], w)
		}
		height = max(height, len(wrapped[i]))
	}
	out := make([]term.Line, height)
	for k := range out {
		var spans []term.Span
		for i, w := range widths {
			if i > 0 {
				spans = append(spans, term.Span{Text: cellSep, Style: m.theme.Quote})
			}
			var cell term.Line
			if k < len(wrapped[i]) {
				cell = wrapped[i][k]
			}
			spans = append(spans, cell.Spans...)
			spans = append(spans, term.Span{Text: strings.Repeat(" ", max(0, w-cell.Width())), Style: m.base})
		}
		out[k].Spans = spans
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
