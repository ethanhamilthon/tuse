package tui

import (
	"fmt"
	"html"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
)

func (e *editor) shift(from, delta int) {
	for i, t := range e.tokens {
		if t.start >= from {
			e.tokens[i].start += delta
			e.tokens[i].end += delta
		}
	}
}

func (e *editor) erase(start int) {
	e.tokens = slices.DeleteFunc(e.tokens, func(t inputRow) bool { return t.start >= start && t.end <= e.pos })
	e.shift(e.pos, start-e.pos)
	e.input = slices.Delete(e.input, start, e.pos)
	e.pos = start
}

func (e *editor) snap(pos, delta int) int {
	for _, t := range e.tokens {
		if t.start < pos && pos < t.end {
			if delta < 0 {
				return t.start
			}
			return t.end
		}
	}
	return pos
}

func (e *editor) step(delta int) int { return e.snap(min(len(e.input), max(0, e.pos+delta)), delta) }

func (e *editor) hashStart() int {
	for i := e.pos - 1; i >= 0 && !unicode.IsSpace(e.input[i]); i-- {
		for _, t := range e.tokens {
			if i >= t.start && i < t.end {
				return -1
			}
		}
		if e.input[i] == '#' {
			return i
		}
	}
	return -1
}

func (e *editor) complete(item string) {
	start := e.hashStart()
	e.erase(start)
	e.insert(item)
	i := 0
	for i < len(e.tokens) && e.tokens[i].start < start {
		i++
	}
	e.tokens = slices.Insert(e.tokens, i, inputRow{start, e.pos})
}

func (a *app) drawInputRow(y int, row inputRow) {
	x := 2
	pos := row.start
	put := func(end int, style tcell.Style) {
		if end > pos {
			text := string(a.input[pos:end])
			a.s.PutStrStyled(x, y, text, style)
			x += displaywidth.String(text)
			pos = end
		}
	}
	for _, t := range a.tokens {
		if t.end <= pos {
			continue
		}
		if t.start >= row.end {
			break
		}
		put(t.start, tcell.StyleDefault)
		put(min(row.end, t.end), a.accent)
	}
	put(row.end, tcell.StyleDefault)
}

func (a *app) expand(prompt string) (string, error) {
	var b strings.Builder
	b.WriteString(prompt)
	seen := map[string]bool{}
	for _, t := range a.tokens {
		name := string(a.input[t.start+1 : t.end])
		if seen[name] {
			continue
		}
		seen[name] = true
		c := a.completes[name]
		attr := ""
		text := c.Text
		if c.File != "" {
			data, err := os.ReadFile(c.File)
			if err != nil {
				return "", err
			}
			text = string(data)
			attr = ` path="` + html.EscapeString(c.File) + `"`
		}
		fmt.Fprintf(&b, "\n\n<%s%s>\n%s", name, attr, text)
		if !strings.HasSuffix(text, "\n") {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "</%s>", name)
	}
	return b.String(), nil
}

func (a *app) submit(wg *sync.WaitGroup) {
	prompt := strings.TrimSpace(string(a.input))
	if prompt == "" {
		return
	}
	expanded, err := a.expand(prompt)
	if err != nil {
		a.add(block{kind: "error", text: err.Error()})
		return
	}
	if a.busy {
		a.pending = expanded
		return
	}
	a.accept(prompt)
	a.run(wg, expanded)
}
