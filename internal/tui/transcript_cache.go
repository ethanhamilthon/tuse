package tui

import (
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

var (
	thinkingStyle = tcell.StyleDefault.Foreground(color.GetColor("#3c3c3c"))
	agentText     = tcell.StyleDefault.Foreground(color.GetColor("#A0A0A0"))
)

type cachedBlock struct {
	block block
	rows  []line
	md    mdState
	at    int
}
type transcriptCache struct {
	diff   int
	width  int
	accent tcell.Style
	blocks []cachedBlock
	rows   []line
}

func (c *transcriptCache) render(blocks []block, width int, accent tcell.Style) []line {
	if width != c.width || accent != c.accent || len(blocks) < len(c.blocks) {
		*c = transcriptCache{diff: c.diff, width: width, accent: accent}
	}
	old := len(c.blocks)
	from := old
	for i, b := range blocks {
		if i == len(c.blocks) {
			c.blocks = append(c.blocks, cachedBlock{})
		} else if c.blocks[i].block == b {
			continue
		}
		c.blocks[i].block = b
		c.blocks[i].rows = c.lines(&c.blocks[i])
		from = min(from, i)
	}
	if from == len(c.blocks) {
		return c.rows
	}
	if from < old {
		c.rows = c.rows[:c.blocks[from].at]
	}
	prev := ""
	for i := from - 1; i >= 0 && prev == ""; i-- {
		if len(c.blocks[i].rows) > 0 {
			prev = c.blocks[i].block.kind
		}
	}
	for i := from; i < len(c.blocks); i++ {
		entry := &c.blocks[i]
		entry.at = len(c.rows)
		if len(entry.rows) == 0 {
			continue
		}
		kind := entry.block.kind
		if prev != "" && (prev == "user" || kind == "user") {
			c.rows = append(c.rows, line{})
		}
		c.rows = append(c.rows, entry.rows...)
		prev = kind
	}
	return c.rows
}

func (c *transcriptCache) lines(entry *cachedBlock) []line {
	b := entry.block
	m := md{max(1, c.width), agentText, tcell.StyleDefault, c.accent, dim}
	switch b.kind {
	case "agent":
	case "tool":
		return toolLines(b, c.width, c.diff)
	case "thinking":
		m = md{max(1, c.width), thinkingStyle, thinkingStyle, thinkingStyle.Italic(true), thinkingStyle}
	default:
		return blockLines(b, c.width, c.accent)
	}
	rows, st := m.render(strings.Trim(b.text, "\n"), entry.md)
	entry.md = st
	if b.kind == "thinking" {
		return reasoningLines(b, trimBlank(rows), c.accent)
	}
	if b.turn != nil {
		return answerLines(*b.turn, rows, c.accent)
	}
	return rows
}
