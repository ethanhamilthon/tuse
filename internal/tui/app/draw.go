package app

import (
	"fmt"
	"strings"
	"time"

	"tusev3/internal/tui/term"
	"tusev3/internal/tui/widget"
)

const (
	maxInputRows = 20
	boxPadX      = 2
	boxPadY      = 1
	listPadX     = 2
	statusRows   = 1
	noModel      = "no model"
	modelSep     = "/"
	askHint      = "answer the question"
	fieldGap     = " "
	sectionGap   = " · "
)

func (a *App) draw() {
	a.screen.Frame(func(c term.Canvas) {
		r := a.screen.Size()
		body, status := r.SplitBottom(statusRows)
		inner := max(1, r.W-2*boxPadX)
		rows := min(max(a.editor.Height(inner), 1), maxInputRows)
		body, box := body.SplitBottom(rows + 2*boxPadY)
		c.Box(box, a.theme.Border)
		a.editor.Draw(c, box.Inset(boxPadX, boxPadY), a.theme)
		if a.suggest.Visible() {
			var list term.Rect
			body, list = body.SplitBottom(a.suggest.Height(r.W))
			a.suggest.Draw(c, list.Inset(listPadX, 0), a.theme)
		}
		a.transcript.Draw(c, body, a.theme)
		a.drawStatus(c, status)
	})
}

func (a *App) drawStatus(c term.Canvas, r term.Rect) {
	if r.H == 0 {
		return
	}
	c.Fill(r, a.theme.Panel)
	left, style := tilde(a.cwd), a.theme.Dim
	if a.busy {
		d := time.Since(a.started)
		left, style = fmt.Sprintf("%s %ds", term.Spinner[int(d/frameTime)%len(term.Spinner)], int(d.Seconds())), a.theme.Accent
	}
	if len(a.questions) > 0 {
		left, style = askHint, a.theme.Accent
	}
	right := a.status(r.W - term.Width(left) - 1)
	x := max(0, r.W-term.Width(right))
	if x > term.Width(left) {
		c.Put(r.X, r.Y, left, style.Background(a.theme.Panel.GetBackground()))
	}
	c.Put(x, r.Y, right, a.theme.Dim.Background(a.theme.Panel.GetBackground()))
}

func (a *App) status(width int) string {
	s := a.Agent.Brief()
	model := s.Model.String()
	if model == "" {
		model = noModel
	}
	right := model + modelSep + string(s.Effort)
	fields := append([]string{sectionGap + widget.ContextField(s.Context)}, widget.UsageFields(s.Usage)...)
	for i, f := range fields {
		if i > 0 {
			f = fieldGap + f
		}
		if term.Width(right+f) > width {
			break
		}
		right += f
	}
	return strings.TrimSpace(right)
}
