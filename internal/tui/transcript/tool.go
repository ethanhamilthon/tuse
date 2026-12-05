package transcript

import (
	"fmt"
	"strings"

	"tusev3/internal/entities"
	"tusev3/internal/tui/term"
)

type toolState int

const (
	toolWriting toolState = iota
	toolRunning
	toolDone
)

const (
	writingText = "writing..."
	runningText = "running..."
	moreLines   = "... %d more lines"
	taskRows    = 5
	askLabel    = "[ask]"
	optionMark  = "  • "
)

type toolBlock struct {
	name     string
	state    toolState
	argBytes int
	ops      []entities.Op
}

func (b *toolBlock) live() bool { return false }

func (b *toolBlock) render(width int, o options) []term.Line {
	t := o.theme
	if len(b.ops) == 0 {
		if b.state == toolDone {
			return nil
		}
		status := runningText
		if b.state == toolWriting {
			status = fmt.Sprintf("%s %d B", writingText, b.argBytes)
			if b.argBytes >= 1000 {
				status = fmt.Sprintf("%s %.1f KB", writingText, float64(b.argBytes)/1000)
			}
		}
		return []term.Line{header("["+b.name+"]", t.Op(b.name), status, t.Dim)}
	}
	var out []term.Line
	for _, op := range b.ops {
		label := op.Label()
		out = append(out, header(label, t.Op(string(op.Kind)), term.OneRow(op.Summary(), width-term.Width(label)-1), t.Args))
		out = append(out, diffLines(op.Diff, width, o)...)
	}
	return out
}

func diffLines(diff []entities.DiffLine, width int, o options) []term.Line {
	limit := len(diff)
	if !o.expanded {
		limit = min(limit, o.diffLines)
	}
	numWidth := 1
	for _, l := range diff {
		numWidth = max(numWidth, len(fmt.Sprint(l.N)))
	}
	var out []term.Line
	for _, l := range diff[:limit] {
		style := o.theme.Added
		if l.Sign == entities.DiffRemoved {
			style = o.theme.Removed
		}
		num := fmt.Sprintf("%*d ", numWidth, l.N)
		text := term.Cut(term.Detab(l.Sign+" "+l.Text), width-len(num))
		out = append(out, term.Line{Spans: []term.Span{{Text: num, Style: o.theme.LineNum}, {Text: text, Style: style}}})
	}
	if hidden := len(diff) - limit; hidden > 0 {
		out = append(out, term.Plain(fmt.Sprintf(moreLines, hidden), o.theme.Dim))
	}
	return out
}

type taskBlock struct{ task entities.Task }

func (b *taskBlock) live() bool { return false }

func (b *taskBlock) render(width int, o options) []term.Line {
	t := o.theme
	label := "[" + string(entities.OpTask) + "]"
	summary := fmt.Sprintf("%s · exit %d · %s", b.task.Cwd, b.task.Result.Exit, entities.OneLine(b.task.Command))
	out := []term.Line{header(label, t.Op(string(entities.OpTask)), term.OneRow(summary, width-len(label)-1), t.Args)}
	rows := trimBlank(term.WrapText(strings.Trim(b.task.Output(), "\n"), width, t.Dim))
	if !o.expanded {
		rows = rows[max(0, len(rows)-taskRows):]
	}
	return append(out, rows...)
}

type questionBlock struct{ question entities.Question }

func (b *questionBlock) live() bool { return false }

func (b *questionBlock) render(width int, o options) []term.Line {
	t := o.theme
	out := []term.Line{term.Plain(askLabel, t.Op(string(entities.OpAsk)))}
	out = append(out, term.WrapText(b.question.Text, width, t.Base)...)
	for _, opt := range b.question.Options {
		out = append(out, term.WrapText(optionMark+opt, width, t.Dim)...)
	}
	return out
}
