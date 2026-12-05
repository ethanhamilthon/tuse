package term

import (
	"strings"

	"github.com/gdamore/tcell/v3"
)

type Rect struct{ X, Y, W, H int }

func (r Rect) Bottom() int { return r.Y + r.H }

func (r Rect) Inset(dx, dy int) Rect {
	return Rect{r.X + dx, r.Y + dy, max(0, r.W-2*dx), max(0, r.H-2*dy)}
}

func (r Rect) Top(h int) Rect { return Rect{r.X, r.Y, r.W, min(h, r.H)} }

func (r Rect) Rest(h int) Rect {
	h = min(h, r.H)
	return Rect{r.X, r.Y + h, r.W, r.H - h}
}

func (r Rect) SplitBottom(h int) (top, bottom Rect) {
	h = min(max(h, 0), r.H)
	return Rect{r.X, r.Y, r.W, r.H - h}, Rect{r.X, r.Y + r.H - h, r.W, h}
}

type Canvas struct{ s tcell.Screen }

func (c Canvas) Put(x, y int, text string, style tcell.Style) int {
	c.s.PutStrStyled(x, y, text, style)
	return x + Width(text)
}

func (c Canvas) Fill(r Rect, style tcell.Style) {
	row := strings.Repeat(" ", max(0, r.W))
	for y := r.Y; y < r.Bottom(); y++ {
		c.s.PutStrStyled(r.X, y, row, style)
	}
}

func (c Canvas) Line(x, y, width int, l Line) {
	if l.Filled {
		screenWidth, _ := c.s.Size()
		c.Fill(Rect{0, y, screenWidth, 1}, l.Fill)
	}
	for _, s := range l.Spans {
		x = c.Put(x, y, s.Text, s.Style)
	}
}

func (c Canvas) Lines(r Rect, lines []Line) {
	for i, l := range lines[:min(len(lines), r.H)] {
		c.Line(r.X, r.Y+i, r.W, l)
	}
}

func (c Canvas) Box(r Rect, style tcell.Style) {
	if r.W < 2 || r.H < 2 {
		return
	}
	edge := strings.Repeat("─", r.W-2)
	c.Put(r.X, r.Y, "╭"+edge+"╮", style)
	c.Put(r.X, r.Bottom()-1, "╰"+edge+"╯", style)
	for y := r.Y + 1; y < r.Bottom()-1; y++ {
		c.Put(r.X, y, "│", style)
		c.Put(r.X+r.W-1, y, "│", style)
	}
}

func (c Canvas) Cursor(x, y int) { c.s.ShowCursor(x, y) }

func (c Canvas) HideCursor() { c.s.HideCursor() }
