package tui

import (
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v3"
)

type span struct {
	text  string
	style tcell.Style
}

var inlineMarkup = regexp.MustCompile("`([^`]+)`|\\*\\*([^*]+)\\*\\*|\\*([^*]+)\\*")

// Parse only display text, on each snapshot: an unfinished delimiter stays
// literal until its closing delimiter arrives in a later streaming chunk.
func markdown(text string, width int, baseStyle, codeStyle, quoteStyle tcell.Style) []line {
	var rows []line
	fence := 0
	for _, raw := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(raw, " ")
		ticks := len(trimmed) - len(strings.TrimLeft(trimmed, "`"))
		if len(raw)-len(trimmed) <= 3 && ticks >= 3 && (fence == 0 || ticks >= fence && strings.TrimSpace(trimmed[ticks:]) == "") {
			if fence == 0 {
				fence = ticks
			} else {
				fence = 0
			}
			continue
		}
		var runs []span
		if fence != 0 {
			runs = []span{{raw, codeStyle}}
		} else {
			style := baseStyle
			hashes := len(raw) - len(strings.TrimLeft(raw, "#"))
			switch {
			case hashes >= 1 && hashes <= 6 && strings.HasPrefix(raw[hashes:], " "):
				raw = strings.TrimSpace(raw[hashes:])
				style = style.Bold(true)
			case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ "):
				raw = raw[:len(raw)-len(trimmed)] + "• " + trimmed[2:]
			case strings.HasPrefix(raw, "> "):
				raw = "│ " + raw[2:]
				style = quoteStyle
			}
			pos := 0
			for _, m := range inlineMarkup.FindAllStringSubmatchIndex(raw, -1) {
				runs = append(runs, span{raw[pos:m[0]], style})
				for i := 2; i < len(m); i += 2 {
					if m[i] < 0 {
						continue
					}
					s := style
					switch i {
					case 2:
						s = codeStyle
					case 4:
						s = s.Bold(true)
					case 6:
						s = s.Italic(true)
					}
					runs = append(runs, span{raw[m[i]:m[i+1]], s})
					break
				}
				pos = m[1]
			}
			runs = append(runs, span{raw[pos:], style})
		}
		rows = append(rows, wrapRuns(runs, max(1, width))...)
	}
	return rows
}

func wrapRuns(runs []span, width int) []line {
	var text strings.Builder
	for _, r := range runs {
		text.WriteString(r.text)
	}
	var rows []line
	pos, idx, off := 0, 0, 0
	for _, part := range wrapRanges(text.String(), width) {
		var row line
		for pos < part.end {
			r := runs[idx]
			n := min(part.end-pos, len(r.text)-off)
			if n > 0 {
				skip := min(n, max(0, part.start-pos))
				if skip < n {
					row.spans = append(row.spans, span{r.text[off+skip : off+n], r.style})
				}
				pos += n
				off += n
			}
			if off == len(r.text) {
				idx++
				off = 0
			}
		}
		if len(row.spans) == 1 {
			row.text, row.style = row.spans[0].text, row.spans[0].style
			row.spans = nil
		}
		rows = append(rows, row)
	}
	return rows
}
