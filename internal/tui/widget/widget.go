package widget

import "tusev3/internal/tui/term"

type Widget interface {
	Draw(c term.Canvas, r term.Rect, t term.Theme)
}

type Placed struct {
	Widget Widget
	Rect   term.Rect
}

func DrawAll(c term.Canvas, t term.Theme, placed ...Placed) {
	for _, p := range placed {
		p.Widget.Draw(c, p.Rect, t)
	}
}

type Item struct {
	Label   string
	Hint    string
	Payload string
	Current bool
}

func (i Item) Value() string {
	if i.Payload != "" {
		return i.Payload
	}
	return i.Label
}
