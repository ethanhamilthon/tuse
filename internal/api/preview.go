package api

import (
	"strings"
	"tusev3/internal/entities"
)

type callPreview struct {
	call                      entities.ToolCall
	raw                       string
	args                      strings.Builder
	received, length, hexLeft int
	quoted, escaped, skipping bool
}

func (p *callPreview) add(delta string) entities.ToolCall {
	p.received += len(delta)
	for i := 0; i < len(delta); i++ {
		c := delta[i]
		if !p.quoted {
			p.args.WriteByte(c)
			if c == '"' {
				p.quoted = true
				p.length = 0
			}
			continue
		}
		if !p.escaped && c == '"' {
			p.args.WriteByte(c)
			p.quoted = false
			p.skipping = false
			continue
		}
		if !p.escaped && p.hexLeft == 0 && p.length >= 4096 && (c < 128 || c >= 0xc0) {
			p.skipping = true
		}
		if !p.skipping {
			p.args.WriteByte(c)
		}
		if p.hexLeft > 0 {
			p.hexLeft--
		} else if p.escaped && c == 'u' {
			p.hexLeft = 4
		}
		p.length++
		p.escaped = !p.escaped && c == '\\'
	}
	c := p.call
	c.Args = p.args.String()
	return c
}
