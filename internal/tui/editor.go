package tui

import (
	"github.com/clipperhouse/displaywidth"
	"strings"
	"unicode/utf8"
)

type editor struct {
	tokens []inputRow
	input  []rune
	pos    int
}

func (e *editor) insert(s string) {
	r := []rune(s)
	e.shift(e.pos, len(r))
	e.input = append(e.input, make([]rune, len(r))...)
	copy(e.input[e.pos+len(r):], e.input[e.pos:])
	copy(e.input[e.pos:], r)
	e.pos += len(r)
}
func (e *editor) backspace() {
	if e.pos > 0 {
		start := e.step(-1)
		e.erase(start)
	}
}

type inputRow struct{ start, end int }

func (e editor) layout(width int) (rows []inputRow, row, col int) {
	width = max(1, width)
	base := 0
	for _, logical := range strings.Split(string(e.input), "\n") {
		prev := 0
		for _, r := range wrapRanges(logical, width) {
			base += utf8.RuneCountInString(logical[prev:r.start])
			end := r.end
			part := logical[r.start:end]
			next := base + utf8.RuneCountInString(part)
			rows = append(rows, inputRow{base, next})
			base = next
			prev = end
			if end == len(logical) && displaywidth.String(part) >= width {
				rows = append(rows, inputRow{base, base})
			}
		}
		base++ // newline
	}
	for i, r := range rows {
		if r.start > e.pos {
			if i > 0 && e.pos >= rows[i-1].end && r.start > rows[i-1].end && e.input[rows[i-1].end] == ' ' {
				return rows, i, 0
			}
			break
		}
		row = i
	}
	col = displaywidth.String(string(e.input[rows[row].start:e.pos]))
	return
}
func (e *editor) vertical(width, delta int) {
	rows, row, col := e.layout(width)
	target := row + delta
	if target < 0 || target >= len(rows) {
		return
	}
	r := rows[target]
	e.pos = r.start
	g := displaywidth.StringGraphemes(string(e.input[r.start:r.end]))
	for g.Next() {
		n := g.Width()
		if n > col {
			break
		}
		col -= n
		e.pos += utf8.RuneCountInString(g.Value())
	}
	if target+1 < len(rows) && e.pos == rows[target+1].start && e.pos > r.start {
		e.pos--
	}
	e.pos = e.snap(e.pos, delta)
}
