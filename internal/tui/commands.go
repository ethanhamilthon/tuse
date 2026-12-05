package tui

import (
	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
	"maps"
	"slices"
	"strings"
	"unicode"
)

func (a *app) commands() []string {
	if start := a.markStart(); start >= 0 && a.input[start] == '@' {
		return fileItems(string(a.input[start+1 : a.pos]))
	}
	if start := a.markStart(); start >= 0 {
		var items []string
		for _, name := range slices.Sorted(maps.Keys(a.completes)) {
			if strings.HasPrefix(name, string(a.input[start+1:a.pos])) {
				items = append(items, "#"+name)
			}
		}
		return items
	}
	start := a.pos
	for start > 0 && !unicode.IsSpace(a.input[start-1]) {
		start--
	}
	if start == a.pos || a.input[start] != '/' {
		return nil
	}
	prefix := string(a.input[start+1 : a.pos])
	var matches []string
	for _, name := range []string{"efforts", "models", "new", "quit", "resume", "stop"} {
		if strings.HasPrefix(name, prefix) {
			matches = append(matches, name)
		}
	}
	return matches
}

const maxPickerRows = 8

func (a *app) drawCommands(w, bottom int) int {
	items := a.commands()
	if len(a.choices) > 0 {
		items = []string{"no matches"}
		if choices := a.filtered(); len(choices) > 0 {
			items = items[:0]
			for _, c := range choices {
				items = append(items, c.label)
			}
		}
	}
	if len(items) == 0 || w <= 0 || bottom == 0 {
		return bottom
	}
	count := min(bottom, len(items), maxPickerRows)
	first := max(0, a.selected-count+1)
	y := bottom - count
	if y > 0 {
		a.s.PutStrStyled(chatPadding, y-1, strings.Repeat("─", w), dim)
		if a.filter != "" {
			a.s.PutStrStyled(chatPadding+2, y-1, " "+a.filter+" ", a.accent)
		}
	}
	for i, name := range items[first : first+count] {
		label, style := "  "+name, tcell.StyleDefault
		if first+i == a.selected {
			label = "> " + name
			style = style.Background(a.accent.GetForeground()).Foreground(panelBG)
		}
		label += strings.Repeat(" ", max(0, w-displaywidth.String(label)))
		a.s.PutStrStyled(chatPadding, y+i, label, style)
	}
	return max(0, y-1)
}
