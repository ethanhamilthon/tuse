package app

import (
	"cmp"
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
	taskWord     = "task"
	pluralSuffix = "s"
	ruleRows     = 1
)

type box struct{ editor *widget.Editor }

func (b box) Draw(c term.Canvas, r term.Rect, t term.Theme) {
	c.Box(r, t.Border)
	b.editor.Draw(c, r.Inset(boxPadX, boxPadY), t)
}

type rule struct{}

func (rule) Draw(c term.Canvas, r term.Rect, t term.Theme) {
	c.Put(r.X, r.Y, strings.Repeat("─", r.W), t.Border)
}

func (a *App) draw() {
	a.screen.Frame(a.theme.Accent, func(c term.Canvas) {
		r := a.screen.Size()
		body, status := r.SplitBottom(statusRows)
		rows := min(max(a.editor.Height(max(1, r.W-2*boxPadX)), 1), maxInputRows)
		body, input := body.SplitBottom(rows + 2*boxPadY)
		body, list := body.SplitBottom(a.suggest.Height(r.W))
		var line term.Rect
		if a.suggest.Visible() {
			body, line = body.SplitBottom(ruleRows)
		}
		widget.DrawAll(c, a.theme,
			widget.Placed{Widget: a.transcript, Rect: body},
			widget.Placed{Widget: rule{}, Rect: line},
			widget.Placed{Widget: &a.suggest, Rect: list.Inset(listPadX, 0)},
			widget.Placed{Widget: box{&a.editor}, Rect: input},
			widget.Placed{Widget: a.statusBar(), Rect: status},
		)
	})
}

func (a *App) statusBar() widget.Status {
	s := widget.Status{Left: tilde(a.cwd), Right: a.status}
	if a.busy {
		d := time.Since(a.started)
		s.Left, s.Active = fmt.Sprintf("%s %ds", term.Spinner[int(d/frameTime)%len(term.Spinner)], int(d.Seconds())), true
	}
	if len(a.questions) > 0 {
		s.Left, s.Active = askHint, true
	}
	if n := a.tasks(); n > 0 {
		s.Left += sectionGap + fmt.Sprint(n, " ", taskWord)
		if n > 1 {
			s.Left += pluralSuffix
		}
	}
	return s
}

func (a *App) tasks() int {
	if a.Tasks == nil {
		return 0
	}
	return a.Tasks()
}

func (a *App) status(width int) string {
	s := a.Agent.Brief()
	info := a.Agent.Config().Models[s.Model.Name]
	model := cmp.Or(info.Display, s.Model.String())
	if model == "" {
		model = noModel
	}
	right := model + modelSep + string(s.Effort)
	s.Usage.Priced = s.Usage.Priced || info.In != nil || info.Out != nil || info.CacheRead != nil
	fields := append([]string{sectionGap + widget.ContextField(s.Context, info.ContextSize)}, widget.UsageFields(s.Usage)...)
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
