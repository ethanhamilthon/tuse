package term

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
)

const (
	tabWidth = "    "
	ellipsis = "…"
)

type Span struct {
	Text  string
	Style tcell.Style
}

type Line struct {
	Spans  []Span
	Fill   tcell.Style
	Filled bool
}

func Plain(text string, style tcell.Style) Line { return Line{Spans: []Span{{text, style}}} }

func (l Line) Text() string {
	var b strings.Builder
	for _, s := range l.Spans {
		b.WriteString(s.Text)
	}
	return b.String()
}

func (l Line) Width() int { return Width(l.Text()) }

func (l Line) Blank() bool { return strings.TrimSpace(l.Text()) == "" }

func Width(s string) int { return displaywidth.String(s) }

func Detab(s string) string { return strings.ReplaceAll(s, "\t", tabWidth) }

type Range struct{ Start, End int }

func Wrap(text string, width int) []Range {
	width = max(1, width)
	var rows []Range
	start, offset, cells := 0, 0, 0
	boundary, wordCells := 0, 0
	g := displaywidth.StringGraphemes(text)
	for g.Next() {
		value, n := g.Value(), g.Width()
		r, _ := utf8.DecodeRuneInString(value)
		space := unicode.IsSpace(r)
		if cells > 0 && cells+n > width {
			if !space && boundary > start {
				rows = append(rows, Range{start, boundary})
				start, cells = boundary, wordCells
			}
			if cells > 0 && cells+n > width {
				rows = append(rows, Range{start, offset})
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
	return append(rows, Range{start, len(text)})
}

func WrapSpans(spans []Span, width int) []Line {
	var text strings.Builder
	for _, s := range spans {
		text.WriteString(s.Text)
	}
	var rows []Line
	pos, idx, off := 0, 0, 0
	for _, part := range Wrap(text.String(), width) {
		var row Line
		for pos < part.End {
			s := spans[idx]
			n := min(part.End-pos, len(s.Text)-off)
			if n > 0 {
				skip := min(n, max(0, part.Start-pos))
				if skip < n {
					row.Spans = append(row.Spans, Span{s.Text[off+skip : off+n], s.Style})
				}
				pos += n
				off += n
			}
			if off == len(s.Text) {
				idx++
				off = 0
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func WrapText(text string, width int, style tcell.Style) []Line {
	var out []Line
	for logical := range strings.SplitSeq(Detab(text), "\n") {
		out = append(out, WrapSpans([]Span{{logical, style}}, width)...)
	}
	return out
}

func OneRow(text string, width int) string {
	r := Wrap(text, max(2, width))
	if len(r) < 2 {
		return text
	}
	r = Wrap(text, max(1, width-1))
	return strings.TrimRight(text[:r[0].End], " ") + ellipsis
}

func Cut(text string, width int) string {
	if r := Wrap(text, width); len(r) > 0 {
		return text[:r[0].End]
	}
	return text
}
