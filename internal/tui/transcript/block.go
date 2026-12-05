package transcript

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"

	"tusev3/internal/entities"
	"tusev3/internal/tui/term"
	"tusev3/internal/tui/widget"
)

const (
	agentLabel     = "[tuse]"
	reasoningLabel = "[reasoning]"
	collapsedRows  = 5
	fieldSep       = " · "
)

type kind int

const (
	kindUser kind = iota
	kindAgent
	kindThinking
	kindNotice
	kindInfo
	kindError
)

type options struct {
	models    map[string]entities.ModelInfo
	model     string
	theme     term.Theme
	expanded  bool
	diffLines int
	now       time.Time
}

type block interface {
	render(width int, o options) []term.Line
	live() bool
}

type textBlock struct {
	kind       kind
	text       string
	stats      *entities.Stats
	start, end time.Time
}

func (b *textBlock) live() bool { return b.kind == kindThinking && b.end.IsZero() }

func (b *textBlock) render(width int, o options) []term.Line {
	t := o.theme
	text := strings.Trim(b.text, "\n")
	switch b.kind {
	case kindUser:
		lines := term.WrapText(text, width, t.User)
		for i := range lines {
			lines[i].Filled, lines[i].Fill = true, t.User
		}
		return lines
	case kindAgent:
		rows := trimBlank(widget.Markdown(text, width, t, t.Base))
		if b.stats == nil {
			return rows
		}
		fields := append([]string{fmt.Sprintf("%d sec", b.stats.Secs)}, widget.UsageFields(b.stats.Usage, o.models, o.model)...)
		return append([]term.Line{header(agentLabel, t.Accent, strings.Join(fields, " "), t.Dim)}, rows...)
	case kindThinking:
		end := b.end
		if end.IsZero() {
			end = o.now
		}
		rows := trimBlank(term.WrapText(text, width, t.Dim))
		if !o.expanded {
			rows = rows[max(0, len(rows)-collapsedRows):]
		}
		head := header(reasoningLabel, t.Accent, fmt.Sprintf("%d sec", int(end.Sub(b.start).Seconds())), t.Dim)
		return append([]term.Line{head}, rows...)
	case kindError:
		return term.WrapText(text, width, t.Error)
	}
	return term.WrapText(text, width, t.Dim)
}

func header(label string, labelStyle tcell.Style, text string, style tcell.Style) term.Line {
	return term.Line{Spans: []term.Span{{Text: label, Style: labelStyle}, {Text: " " + text, Style: style}}}
}

func trimBlank(rows []term.Line) []term.Line {
	for len(rows) > 0 && rows[len(rows)-1].Blank() {
		rows = rows[:len(rows)-1]
	}
	return rows
}
