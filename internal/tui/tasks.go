package tui

import (
	"strings"

	"tusev3/internal/agent"
	"tusev3/internal/entities"
)

const taskRows = 5

func (a *app) newAgent() {
	bg := agent.Background{Ctx: a.ctx, Done: func(t agent.Task) { a.post(t) }}
	a.agent = agent.New(a.params, a, agent.Tools(a.code, bg)...)
}

func (a *app) taskDone(t agent.Task) {
	msg := t.Message()
	b, _ := taskBlock(msg)
	a.add(b)
	if a.busy {
		a.tasks = append(a.tasks, msg)
	} else {
		a.run(entities.Message{Text: msg})
	}
}

func taskBlock(msg string) (block, bool) {
	rest, ok := strings.CutPrefix(msg, "[task] ")
	if !ok {
		return block{}, false
	}
	parts := strings.SplitN(rest, "\n", 4)
	b := block{kind: "task", name: tilde(parts[0])}
	if len(parts) == 4 {
		b.text = parts[3]
	}
	return b, true
}

func taskLines(b block, width int) []line {
	out := []line{{label: "[task]", labelStyle: toolStyle("task"), text: " " + oneRow(b.name, width-7), style: args}}
	rows := strings.Split(strings.Trim(strings.ReplaceAll(b.text, "\t", "    "), "\n"), "\n")
	for len(rows) > 0 && strings.TrimSpace(rows[len(rows)-1]) == "" {
		rows = rows[:len(rows)-1]
	}
	for _, row := range rows[max(0, len(rows)-taskRows):] {
		if r := wrapRanges(row, width); len(r) > 0 {
			row = row[:r[0].end]
		}
		out = append(out, line{text: row, style: dim})
	}
	return out
}
