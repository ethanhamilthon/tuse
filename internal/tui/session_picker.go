package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"
)

type choice struct {
	label string
	pick  func()
}

func (a *app) sessionChoices() ([]choice, error) {
	s := a.store
	rows, err := s.db.Query(`SELECT id, updated, coalesce(substr(json_extract(data, '$.History[0].Text'), 1, 120), '') FROM sessions WHERE project=? ORDER BY updated DESC, id DESC`, s.project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var choices []choice
	for rows.Next() {
		var id, updated int64
		var title string
		if err := rows.Scan(&id, &updated, &title); err != nil {
			return nil, err
		}
		label := fmt.Sprintf("#%d  %s  %s", id, time.UnixMilli(updated).Format("2006-01-02 15:04"), strings.Join(strings.Fields(title), " "))
		choices = append(choices, choice{label, func() { a.resume(id) }})
	}
	return choices, rows.Err()
}

func (a *app) pickSession() {
	choices, err := a.sessionChoices()
	if err != nil {
		a.add(block{kind: "error", text: "Resume failed: " + err.Error()})
	} else if len(choices) == 0 {
		a.add(block{kind: "status", text: "No saved session for this directory."})
	}
	a.choices, a.selected, a.picker = choices, 0, "sessions"
}

func (a *app) sessionKey(key tcell.Key) bool {
	if len(a.choices) == 0 || key == tcell.KeyCtrlC {
		return false
	}
	switch key {
	case tcell.KeyUp:
		a.selected = (a.selected + len(a.choices) - 1) % len(a.choices)
	case tcell.KeyDown:
		a.selected = (a.selected + 1) % len(a.choices)
	case tcell.KeyEnter, tcell.KeyEsc:
		if key == tcell.KeyEnter {
			a.choices[a.selected].pick()
		}
		a.choices, a.selected, a.picker = nil, 0, ""
	}
	return true
}
