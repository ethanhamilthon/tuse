package transcript

import (
	"time"

	"tusev3/internal/tui/term"
)

func (t *Transcript) lines(width int, theme term.Theme) []term.Line {
	o := options{models: t.models, model: t.model, theme: theme, expanded: t.Expanded, diffLines: t.DiffLines, now: time.Now()}
	var out []term.Line
	var previousCall, previousThinking bool
	for _, b := range t.blocks {
		rows := t.render(b, width, o)
		if len(rows) == 0 {
			continue
		}
		call := false
		switch b.(type) {
		case *toolBlock, *taskBlock:
			call = true
		}
		text, ok := b.(*textBlock)
		thinking := ok && text.kind == kindThinking
		joined := call && (previousCall || previousThinking) || thinking && previousCall
		if len(out) > 0 && !joined {
			out = append(out, term.Line{})
		}
		out = append(out, rows...)
		previousCall, previousThinking = call, thinking
	}
	return out
}

func (t *Transcript) render(b block, width int, o options) []term.Line {
	if c, ok := t.cache[b]; ok && c.width == width && c.expanded == o.expanded {
		return c.lines
	}
	rows := b.render(width, o)
	if !b.live() {
		t.cache[b] = cached{width, o.expanded, rows}
	}
	return rows
}

func (t *Transcript) Draw(c term.Canvas, r term.Rect, theme term.Theme) {
	area := r.Inset(padding, 0)
	if area.W <= 0 || area.H <= 0 {
		return
	}
	out := t.lines(area.W, theme)
	if t.scroll > 0 {
		t.scroll += len(out) - t.total
	}
	t.total, t.page = len(out), area.H
	t.scroll = min(max(t.scroll, 0), max(len(out)-area.H, 0))
	end := len(out) - t.scroll
	out = out[max(end-area.H, 0):end]
	c.Lines(term.Rect{X: area.X, Y: area.Bottom() - len(out), W: area.W, H: len(out)}, out)
}
