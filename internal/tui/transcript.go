package tui

import (
	"fmt"
	"strings"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type block struct{ kind, name, text, diff string }
type line struct {
	label, text       string
	labelStyle, style tcell.Style
	spans             []span // styled Markdown runs, when present
}

var toolColors = map[string]string{
	"list": "#8FA4B8", "read": "#8FA4B8", "grep": "#8FA4B8",
	"write": "#93A88F", "patch": "#93A88F", "append": "#93A88F",
	"bash": "#B6A184", "delete": "#BC9393",
}

func transcript(blocks []block, width int, accent tcell.Style) []line {
	var cache transcriptCache
	return cache.render(blocks, width, accent)
}

func blockLines(b block, width int, accent tcell.Style) []line {
	var out []line
	text := strings.Trim(strings.ReplaceAll(b.text, "\t", "    "), "\n")
	if text == "" && b.kind != "tool" {
		return nil
	}
	label := ""
	style, ls := tcell.StyleDefault, tcell.StyleDefault
	switch b.kind {
	case "user":
		style = style.Background(accent.GetForeground()).Foreground(panelBG)
		for _, logical := range strings.Split(text, "\n") {
			for _, r := range wrapRanges(logical, width) {
				out = append(out, line{text: logical[r.start:r.end], style: style})
			}
		}
		return out
	case "agent":
		return markdown(text, width, tcell.StyleDefault, accent, dim)
	case "thinking":
		muted := tcell.StyleDefault.Foreground(color.GetColor("#555555"))
		return markdown(text, width, muted, muted.Italic(true), muted)
	case "status":
		style = dim
	case "tool":
		label = "[" + b.name + "]"
		if i := strings.IndexAny(text, "\r\n"); i >= 0 {
			text = text[:i] + "…"
		}
		var preview []line
		if b.diff != "" && b.name != "delete" {
			var added, removed, first int
			preview, added, removed, first = editPreview(b.diff, width)
			if first > 0 && (b.name == "patch" || b.name == "append") {
				text += fmt.Sprintf(":%d", first)
			}
			text += fmt.Sprintf(" +%d/-%d", added, removed)
		}
		label = displaywidth.TruncateString(label, width, "…")
		if room := width - displaywidth.String(label); room > 0 {
			text = displaywidth.TruncateString(" "+text, room, "…")
		} else {
			text = ""
		}
		style = style.Foreground(color.DimGray)
		if b.name == "delete" {
			style = style.Foreground(color.GetColor("#A97678"))
		}
		c := toolColors[b.name]
		if c == "" {
			c = "#9CA3AD"
		}
		ls = ls.Foreground(color.GetColor(c))
		out = append(out, line{label, text, ls, style, nil})
		return append(out, preview...)
	}
	remaining := len(label)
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
			part := logical[:end]
			k := min(remaining, len(part))
			out = append(out, line{part[:k], part[k:], ls, style, nil})
			remaining -= k
			logical = logical[end:]
			if logical == "" {
				break
			}
		}
	}
	return out
}

// Count all changed source lines, but keep only the first ten for the preview.
func editPreview(diff string, width int) (rows []line, added, removed, first int) {
	const limit = 10
	inHunk := false
	var oldLine, newLine int
	for raw := range strings.Lines(diff) {
		if strings.HasPrefix(raw, "@@ ") {
			fields := strings.Fields(raw)
			if len(fields) >= 4 {
				_, oldErr := fmt.Sscanf(fields[1], "-%d", &oldLine)
				_, newErr := fmt.Sscanf(fields[2], "+%d", &newLine)
				inHunk = oldErr == nil && newErr == nil
			}
			continue
		}
		if !inHunk {
			continue
		}
		var lineNo int
		var tint color.Color
		switch raw[0] {
		case '+':
			lineNo = newLine
			newLine++
			added++
			tint = color.GetColor("#779880")
		case '-':
			lineNo = oldLine
			oldLine++
			removed++
			tint = color.GetColor("#A97678")
		case ' ':
			oldLine++
			newLine++
			continue
		default:
			continue
		}
		if first == 0 {
			first = lineNo
		}
		if len(rows) < limit {
			content := strings.TrimSuffix(strings.TrimSuffix(raw[1:], "\n"), "\r")
			label := displaywidth.TruncateString(fmt.Sprint(lineNo), width, "…")
			text := " " + raw[:1] + " " + strings.ReplaceAll(content, "\t", "    ")
			rows = append(rows, line{
				label: label, labelStyle: tcell.StyleDefault.Foreground(color.GetColor("#454545")),
				text: displaywidth.TruncateString(text, max(0, width-displaywidth.String(label)), "…"), style: tcell.StyleDefault.Foreground(tint),
			})
		}
	}
	if hidden := added + removed - len(rows); hidden > 0 {
		text := fmt.Sprintf("  … %d more lines", hidden)
		rows = append(rows, line{text: displaywidth.TruncateString(text, width, "…"), style: tcell.StyleDefault.Foreground(color.DimGray)})
	}
	return
}
