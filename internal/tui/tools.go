package tui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

var (
	removed = tcell.StyleDefault.Foreground(color.GetColor("#E06C75"))
	added   = tcell.StyleDefault.Foreground(color.GetColor("#98C379"))
)

func toolLines(b block, width, diffMax int, accent tcell.Style) []line {
	if b.text == "" {
		if b.output >= 0 {
			return nil
		}
		return []line{{label: "[" + b.name + "]", labelStyle: accent, text: " running", style: dim}}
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
			for k, r := range wrapRanges(rest, max(1, width-len(label)-2)) {
				l := line{text: " " + rest[r.start:r.end]}
				if k == 0 {
					l.label, l.labelStyle = label+"]", accent
				}
				out = append(out, l)
			}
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
		style := added
		if strings.HasPrefix(strings.TrimLeft(row, " 0123456789"), "-") {
			style = removed
		}
		out = append(out, line{text: row, style: style})
	}
	flush()
	return out
}
