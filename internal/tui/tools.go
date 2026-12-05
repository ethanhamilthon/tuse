package tui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

var (
	removed = tcell.StyleDefault.Foreground(color.GetColor("#9A6366"))
	added   = tcell.StyleDefault.Foreground(color.GetColor("#6E8A6A"))
	lineNum = tcell.StyleDefault.Foreground(color.GetColor("#4A4A4A"))
	args    = tcell.StyleDefault.Foreground(color.GetColor("#6E6E6E"))
)

var toolColors = map[string]string{
	"read":   "#7FA7C9",
	"list":   "#8FB5A3",
	"grep":   "#C9B37E",
	"bash":   "#C99A7E",
	"spawn":  "#B89A8C",
	"task":   "#B89A8C",
	"write":  "#86BDB8",
	"edits":  "#86BDB8",
	"append": "#86BDB8",
}

func toolStyle(name string) tcell.Style {
	if c, ok := toolColors[strings.Trim(name, "[]")]; ok {
		return tcell.StyleDefault.Foreground(color.GetColor(c))
	}
	return tcell.StyleDefault.Foreground(color.GetColor("#A0A0A0"))
}

func oneRow(text string, width int) string {
	r := wrapRanges(text, max(2, width))
	if len(r) < 2 {
		return text
	}
	r = wrapRanges(text, max(1, width-1))
	return strings.TrimRight(text[:r[0].end], " ") + "…"
}

func toolLines(b block, width, diffMax int) []line {
	if b.text == "" {
		if b.output >= 0 {
			return nil
		}
		return []line{{label: "[" + b.name + "]", labelStyle: toolStyle(b.name), text: " writing...", style: dim}}
	}
	var out []line
	shown, hidden := 0, 0
	flush := func() {
		if hidden > 0 {
			out = append(out, line{text: fmt.Sprintf("... %d more lines", hidden), style: dim})
		}
		shown, hidden = 0, 0
	}
	for _, row := range strings.Split(strings.ReplaceAll(b.text, "\t", "    "), "\n") {
		if label, rest, ok := strings.Cut(row, "] "); ok && strings.HasPrefix(row, "[") {
			flush()
			text := oneRow(rest, width-len(label)-2)
			out = append(out, line{label: label + "]", labelStyle: toolStyle(label), text: " " + text, style: args})
			continue
		}
		if shown == diffMax {
			hidden++
			continue
		}
		shown++
		if r := wrapRanges(row, width); len(r) > 0 {
			row = row[:r[0].end]
		}
		text := strings.TrimLeft(row, " 0123456789")
		style := added
		if strings.HasPrefix(text, "-") {
			style = removed
		}
		out = append(out, line{label: row[:len(row)-len(text)], labelStyle: lineNum, text: text, style: style})
	}
	flush()
	return out
}
