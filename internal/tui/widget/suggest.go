package widget

import (
	"slices"
	"strings"

	"tusev3/internal/tui/term"
)

const (
	suggestRows = 8
	hintGap     = "  "
)

type Suggest struct {
	Items    []Item
	Selected int
}

func (s *Suggest) Set(items []Item) {
	previous := s.Current()
	s.Items, s.Selected = items, 0
	if i := slices.Index(items, previous); i >= 0 {
		s.Selected = i
	} else if i := slices.IndexFunc(items, func(it Item) bool { return it.Current }); i >= 0 {
		s.Selected = i
	}
}

func (s *Suggest) Visible() bool { return len(s.Items) > 0 }

func (s *Suggest) Current() Item {
	if s.Selected < len(s.Items) {
		return s.Items[s.Selected]
	}
	return Item{}
}

func (s *Suggest) Move(delta int) {
	if n := len(s.Items); n > 0 {
		s.Selected = (s.Selected + delta + n) % n
	}
}

func (s *Suggest) Height(int) int { return min(len(s.Items), suggestRows) }

func (s *Suggest) Draw(c term.Canvas, r term.Rect, theme term.Theme) {
	first := max(0, s.Selected-r.H+1)
	for i := range min(r.H, len(s.Items)-first) {
		it := s.Items[first+i]
		style, hint := theme.Base, theme.Dim
		if first+i == s.Selected {
			style, hint = theme.Accent, theme.Accent
		}
		tail := ""
		if it.Hint != "" {
			tail = hintGap + it.Hint
		}
		x := c.Put(r.X, r.Y+i, term.OneRow(it.Label, max(1, r.W-term.Width(tail))), style)
		c.Put(x, r.Y+i, term.OneRow(tail, max(0, r.X+r.W-x)), hint)
	}
}

func Filter(items []Item, query string) []Item {
	query = strings.ToLower(query)
	var out []Item
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Label), query) {
			out = append(out, it)
		}
	}
	return out
}
