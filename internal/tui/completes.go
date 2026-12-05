package tui

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
	"tusev3/internal/entities"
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

func (e *editor) markStart() int {
	for i := e.pos - 1; i >= 0 && !unicode.IsSpace(e.input[i]); i-- {
		for _, t := range e.tokens {
			if i >= t.start && i < t.end {
				return -1
			}
		}
		if e.input[i] == '#' || e.input[i] == '@' {
			return i
		}
	}
	return -1
}

func (e *editor) complete(item string) {
	e.erase(e.markStart())
	e.token(item)
}

func (e *editor) attach(url string) {
	if e.images == nil {
		e.images = map[string]string{}
	}
	label := fmt.Sprintf("Image %02d", len(e.images)+1)
	e.images[label] = url
	e.token(label)
}

func (e *editor) token(text string) {
	start := e.pos
	e.insert(text)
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

func (a *app) expand(prompt string) (entities.Message, error) {
	var msg entities.Message
	var b strings.Builder
	b.WriteString(prompt)
	seen := map[string]bool{}
	for _, t := range a.tokens {
		name := string(a.input[t.start:t.end])
		if seen[name] {
			continue
		}
		seen[name] = true
		if url, ok := a.images[name]; ok {
			msg.Images = append(msg.Images, url)
			continue
		}
		name, path, text, err := a.context(name)
		if err != nil {
			return msg, err
		}
		attr := ""
		if path != "" {
			attr = ` path="` + html.EscapeString(path) + `"`
		}
		fmt.Fprintf(&b, "\n\n<%s%s>\n%s", name, attr, text)
		if !strings.HasSuffix(text, "\n") {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "</%s>", name)
	}
	msg.Text = b.String()
	return msg, nil
}

func (a *app) context(token string) (name, path, text string, err error) {
	if p, ok := strings.CutPrefix(token, "@"); ok {
		path, err = filepath.Abs(home(p))
		if err != nil {
			return "", "", "", err
		}
		text, err = readContext(path)
		return "file", path, text, err
	}
	name = token[1:]
	c := a.completes[name]
	if c.File == "" {
		return name, "", c.Text, nil
	}
	data, err := os.ReadFile(c.File)
	return name, c.File, string(data), err
}

func (a *app) submit() {
	prompt := strings.TrimSpace(string(a.input))
	if prompt == "" {
		return
	}
	expanded, err := a.expand(prompt)
	if err != nil {
		a.add(block{kind: "error", text: err.Error()})
		return
	}
	a.hook("user", "", "TUSE_USER_MESSAGE="+expanded.Text)
	if a.busy {
		a.pending = expanded
		return
	}
	a.accept(prompt)
	a.run(expanded)
}
