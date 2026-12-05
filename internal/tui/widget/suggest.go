package widget

import (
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
	current := s.Current()
	s.Items, s.Selected = items, 0
	for i, it := range items {
		if it == current {
			s.Selected = i
		}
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
		label := term.OneRow(it.Label, r.W)
		x := c.Put(r.X, r.Y+i, label, style)
		if it.Hint != "" && x+len(hintGap) < r.X+r.W {
			c.Put(x, r.Y+i, term.OneRow(hintGap+it.Hint, r.X+r.W-x), hint)
		}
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
