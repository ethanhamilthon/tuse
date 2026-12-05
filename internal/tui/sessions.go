package tui

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
	"tusev3/internal/entities"
)

type sessions struct {
	db      *sql.DB
	project string
	id      int64
}

type snapshot struct {
	History       []entities.Message
	Usage         entities.Usage
	ContextTokens int64
	Diffs         map[string]string `json:",omitempty"`
}

func openSessions() (*sessions, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	project, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".tuse", "sessions")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "history.db"))
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sessions (id INTEGER PRIMARY KEY, project TEXT NOT NULL, data BLOB NOT NULL, updated INTEGER NOT NULL)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &sessions{db: db, project: project}, nil
}

func (s *sessions) save(state snapshot) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if s.id != 0 {
		_, err = s.db.Exec(`UPDATE sessions SET data=?, updated=unixepoch('subsec')*1000 WHERE id=?`, data, s.id)
		return err
	}
	result, err := s.db.Exec(`INSERT INTO sessions(project,data,updated) VALUES (?,?,unixepoch('subsec')*1000)`, s.project, data)
	if err == nil {
		s.id, err = result.LastInsertId()
	}
	return err
}

func (a *app) resume(s *sessions, id int64) {
	var data []byte
	err := s.db.QueryRow(`SELECT data FROM sessions WHERE project=? AND id=?`, s.project, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		a.add(block{kind: "status", text: "No saved session for this directory."})
		return
	}
	var state snapshot
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil {
		a.add(block{kind: "error", text: "Resume failed: " + err.Error()})
		return
	}
	s.id = id
	a.agent.Restore(state.History)
	a.session, a.contextTokens = state.Usage, state.ContextTokens
	a.out, a.toolRows = nil, make(map[string]int)
	a.scroll, a.total = 0, 0
	for _, msg := range state.History {
		switch msg.Role {
		case entities.RoleUser:
			a.add(block{kind: "user", text: msg.Text})
		case entities.RoleAssistant:
			if msg.Summary != "" {
				a.add(block{kind: "thinking", text: msg.Summary})
			}
			a.add(block{kind: "agent", text: msg.Text})
			for _, call := range msg.Calls {
				a.toolRows[call.ID] = len(a.out)
				a.add(block{kind: "tool", name: call.Name, text: a.agent.ToolSummary(call.Name, call.Args), diff: state.Diffs[call.ID]})
			}
		}
	}
	a.add(block{kind: "status", text: "Session resumed."})
}

func (a *app) snapshot() snapshot {
	diffs := make(map[string]string)
	for id, row := range a.toolRows {
		if diff := a.out[row].diff; diff != "" {
			diffs[id] = diff
		}
	}
	return snapshot{History: a.agent.History(), Usage: a.session, ContextTokens: a.contextTokens, Diffs: diffs}
}
