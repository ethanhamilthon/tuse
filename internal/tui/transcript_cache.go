package tui

import "github.com/gdamore/tcell/v3"

type cachedBlock struct {
	block block
	rows  []line
}
type transcriptCache struct {
	width  int
	accent tcell.Style
	blocks []cachedBlock
	rows   []line
}

func (c *transcriptCache) render(blocks []block, width int, accent tcell.Style) []line {
	if width != c.width || accent != c.accent || len(blocks) < len(c.blocks) {
		*c = transcriptCache{width: width, accent: accent}
	}
	changed := false
	for i, b := range blocks {
		if i == len(c.blocks) {
			c.blocks = append(c.blocks, cachedBlock{})
		} else if c.blocks[i].block == b {
			continue
		}
		c.blocks[i] = cachedBlock{b, blockLines(b, width, accent)}
		changed = true
	}
	if changed {
		c.rows = nil
		prev := ""
		for _, entry := range c.blocks {
			if len(entry.rows) == 0 {
				continue
			}
			kind := entry.block.kind
			if prev != "" && !(prev == "tool" && (kind == "tool" || kind == "thinking") || prev == "thinking" && kind == "tool") && (kind != "status" || prev == "agent") {
				c.rows = append(c.rows, line{})
			}
			c.rows = append(c.rows, entry.rows...)
			prev = kind
		}
	}
	return c.rows
}
