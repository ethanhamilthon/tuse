package widget

import "tusev3/internal/tui/term"

type Status struct {
	Left   string
	Active bool
	Right  func(width int) string
}

func (s Status) Draw(c term.Canvas, r term.Rect, t term.Theme) {
	if r.H == 0 {
		return
	}
	bg := t.Panel.GetBackground()
	c.Fill(r, t.Panel)
	style := t.Dim
	if s.Active {
		style = t.Accent
	}
	right := s.Right(r.W - term.Width(s.Left) - 1)
	x := max(0, r.W-term.Width(right))
	if x > term.Width(s.Left) {
		c.Put(r.X, r.Y, s.Left, style.Background(bg))
	}
	c.Put(x, r.Y, right, t.Dim.Background(bg))
}
