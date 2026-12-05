package tui

import (
	"unicode"
	"unicode/utf8"

	"github.com/clipperhouse/displaywidth"
)

type wrapRange struct{ start, end int }

func wrapRanges(text string, width int) []wrapRange {
	width = max(1, width)
	var rows []wrapRange
	start, offset, cells := 0, 0, 0
	boundary, wordCells := 0, 0
	g := displaywidth.StringGraphemes(text)
	for g.Next() {
		value, n := g.Value(), g.Width()
		r, _ := utf8.DecodeRuneInString(value)
		space := unicode.IsSpace(r)
		if cells > 0 && cells+n > width {
			if !space && boundary > start {
				rows = append(rows, wrapRange{start, boundary})
				start, cells = boundary, wordCells
			}
			if cells > 0 && cells+n > width {
				rows = append(rows, wrapRange{start, offset})
				start, cells, wordCells = offset, 0, 0
			}
		}
		offset += len(value)
		if value == " " && cells == 0 && len(rows) > 0 {
			start = offset
			continue
		}
		cells += n
		if space {
			boundary = offset
			wordCells = 0
		} else {
			wordCells += n
		}
	}
	return append(rows, wrapRange{start, len(text)})
}
