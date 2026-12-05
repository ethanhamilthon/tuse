package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
)

type block struct {
	kind, name, text string
	output, secs     int
	start            time.Time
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
		return taskLines(b, width, accent)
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
	case "tool":
		return codeLines(b, width, accent)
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

func codeLines(b block, width int, accent tcell.Style) []line {
	status := "running"
	if b.output >= 0 {
		status = fmt.Sprintf("%d B output", b.output)
	}
	out := []line{{label: "[" + b.name + "]", labelStyle: accent, text: " " + status, style: dim}}
	var row []span
	for _, run := range collapseStrings(highlightJS(strings.ReplaceAll(strings.Trim(b.text, "\n"), "\t", "    ")), accent) {
		parts := strings.Split(run.text, "\n")
		for i, part := range parts {
			if i > 0 {
				out = append(out, wrapRuns(row, width)...)
				row = nil
			}
			row = append(row, span{part, run.style})
		}
	}
	return append(out, wrapRuns(row, width)...)
}

func collapseStrings(runs []span, accent tcell.Style) []span {
	var out []span
	for _, r := range runs {
		body, ok := strings.CutPrefix(r.text, "\x60")
		if r.style != codeString || !ok || !strings.Contains(body, "\n") {
			out = append(out, r)
			continue
		}
		body, closed := strings.CutSuffix(body, "\x60")
		first, _, _ := strings.Cut(strings.TrimLeft(body, " \n"), "\n")
		out = append(out, span{"\x60" + first, codeString}, span{"...", accent})
		if closed {
			out = append(out, span{"\x60", codeString})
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
