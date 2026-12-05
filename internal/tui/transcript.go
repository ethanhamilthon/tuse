package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
	"tusev3/internal/entities"
)

type block struct {
	kind, name, text string
	output, secs     int
	start            time.Time
	turn             *entities.Turn
}

const reasoningRows = 5

type line struct {
	label, text       string
	labelStyle, style tcell.Style
	spans             []span // styled Markdown runs, when present
}

func transcript(blocks []block, width int, accent tcell.Style) []line {
	var cache transcriptCache
	return cache.render(blocks, width, accent)
}

func blockLines(b block, width int, accent tcell.Style) []line {
	var out []line
	text := strings.Trim(strings.ReplaceAll(b.text, "\t", "    "), "\n")
	if b.kind == "task" {
		return taskLines(b, width)
	}
	if text == "" && b.kind != "tool" {
		return nil
	}
	style := tcell.StyleDefault
	switch b.kind {
	case "user":
		style = style.Background(accent.GetForeground()).Foreground(panelBG)
		for _, logical := range strings.Split(text, "\n") {
			for _, r := range wrapRanges(logical, width) {
				out = append(out, line{text: logical[r.start:r.end], style: style})
			}
		}
		return out
	case "status":
		style = dim
	}
	for _, logical := range strings.Split(text, "\n") {
		for {
			end, cells := len(logical), 0
			for i, r := range logical {
				n := displaywidth.Rune(r)
				if i > 0 && cells+n > max(width, 1) {
					end = i
					break
				}
				cells += n
			}
			out = append(out, line{text: logical[:end], style: style})
			logical = logical[end:]
			if logical == "" {
				break
			}
		}
	}
	return out
}

func reasoningLines(b block, rows []line, accent tcell.Style) []line {
	status := ""
	if !b.start.IsZero() {
		status = fmt.Sprintf(" %d sec", b.secs)
	}
	head := line{label: "[reasoning]", labelStyle: accent, text: status, style: dim}
	return append([]line{head}, rows[max(0, len(rows)-reasoningRows):]...)
}

func answerLines(t entities.Turn, rows []line, accent tcell.Style) []line {
	status := fmt.Sprintf(" %d sec ·", t.Secs) + strings.Join(usageFields(t.Usage), "")
	return append([]line{{label: "[tuse]", labelStyle: accent, text: status, style: dim}}, rows...)
}

func trimBlank(rows []line) []line {
	for len(rows) > 0 && blank(rows[len(rows)-1]) {
		rows = rows[:len(rows)-1]
	}
	return rows
}

func blank(l line) bool {
	text := l.label + l.text
	for _, s := range l.spans {
		text += s.text
	}
	return strings.TrimSpace(text) == ""
}
