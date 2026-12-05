package widget

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"

	"tusev3/internal/tui/term"
)

type Token struct {
	Label   string
	Payload string
	start   int
	end     int
}

type row struct{ start, end int }

type Editor struct {
	input  []rune
	pos    int
	tokens []Token
}

func (e *Editor) Text() string { return string(e.input) }

func (e *Editor) Empty() bool { return len(e.input) == 0 }

func (e *Editor) Reset() { *e = Editor{} }

func (e *Editor) SetText(s string) {
	e.Reset()
	e.Insert(s)
}

func (e *Editor) Tokens() []Token { return slices.Clone(e.tokens) }

func (e *Editor) Insert(s string) {
	r := []rune(s)
	e.shift(e.pos, len(r))
	e.input = slices.Insert(e.input, e.pos, r...)
	e.pos += len(r)
}

func (e *Editor) InsertToken(label, payload string) {
	start := e.pos
	e.Insert(label)
	i := 0
	for i < len(e.tokens) && e.tokens[i].start < start {
		i++
	}
	e.tokens = slices.Insert(e.tokens, i, Token{Label: label, Payload: payload, start: start, end: e.pos})
}

func (e *Editor) Backspace() {
	if e.pos > 0 {
		e.erase(e.step(-1))
	}
}

func (e *Editor) Move(delta int) { e.pos = e.step(delta) }

func (e *Editor) Word() (int, string) {
	for i := e.pos - 1; i >= 0; i-- {
		if e.inToken(i) {
			return -1, ""
		}
		if unicode.IsSpace(e.input[i]) {
			return i + 1, string(e.input[i+1 : e.pos])
		}
	}
	return 0, string(e.input[:e.pos])
}

func (e *Editor) ReplaceWord(start int, label, payload string) {
	if start < 0 {
		return
	}
	e.erase(start)
	if payload == "" {
		e.Insert(label)
		return
	}
	e.InsertToken(label, payload)
}

func (e *Editor) inToken(i int) bool {
	for _, t := range e.tokens {
		if i >= t.start && i < t.end {
			return true
		}
	}
	return false
}

func (e *Editor) shift(from, delta int) {
	for i, t := range e.tokens {
		if t.start >= from {
			e.tokens[i].start += delta
			e.tokens[i].end += delta
		}
	}
}

func (e *Editor) erase(start int) {
	e.tokens = slices.DeleteFunc(e.tokens, func(t Token) bool { return t.start >= start && t.end <= e.pos })
	e.shift(e.pos, start-e.pos)
	e.input = slices.Delete(e.input, start, e.pos)
	e.pos = start
}

func (e *Editor) snap(pos, delta int) int {
	for _, t := range e.tokens {
		if t.start < pos && pos < t.end {
			if delta < 0 {
				return t.start
			}
			return t.end
		}
	}
	return pos
}

func (e *Editor) step(delta int) int { return e.snap(min(len(e.input), max(0, e.pos+delta)), delta) }

func (e *Editor) layout(width int) (rows []row, cur, col int) {
	width = max(1, width)
	base := 0
	for logical := range strings.SplitSeq(string(e.input), "\n") {
		prev := 0
		for _, r := range term.Wrap(logical, width) {
			base += utf8.RuneCountInString(logical[prev:r.Start])
			part := logical[r.Start:r.End]
			next := base + utf8.RuneCountInString(part)
			rows = append(rows, row{base, next})
			base, prev = next, r.End
			if r.End == len(logical) && displaywidth.String(part) >= width {
				rows = append(rows, row{base, base})
			}
		}
		base++
	}
	for i, r := range rows {
		if r.start > e.pos {
			if i > 0 && e.pos >= rows[i-1].end && r.start > rows[i-1].end && e.input[rows[i-1].end] == ' ' {
				return rows, i, 0
			}
			break
		}
		cur = i
	}
	col = displaywidth.String(string(e.input[rows[cur].start:e.pos]))
	return
}

func (e *Editor) Vertical(width, delta int) bool {
	rows, cur, col := e.layout(width)
	target := cur + delta
	if target < 0 || target >= len(rows) {
		return false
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
	return true
}

func (e *Editor) Height(width int) int {
	rows, _, _ := e.layout(width)
	return len(rows)
}

func (e *Editor) Draw(c term.Canvas, r term.Rect, t term.Theme) {
	text, token := t.Base, t.Accent
	rows, cur, col := e.layout(r.W)
	first := max(0, cur-r.H+1)
	for i := range min(r.H, len(rows)-first) {
		e.drawRow(c, r.X, r.Y+i, rows[first+i], text, token)
	}
	c.Cursor(r.X+col, r.Y+cur-first)
}

func (e *Editor) drawRow(c term.Canvas, x, y int, rw row, text, token tcell.Style) {
	pos := rw.start
	put := func(end int, style tcell.Style) {
		if end > pos {
			x = c.Put(x, y, string(e.input[pos:end]), style)
			pos = end
		}
	}
	for _, t := range e.tokens {
		if t.end <= pos {
			continue
		}
		if t.start >= rw.end {
			break
		}
		put(t.start, text)
		put(min(rw.end, t.end), token)
	}
	put(rw.end, text)
}
