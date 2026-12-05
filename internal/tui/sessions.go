package tui

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
	"tusev3/internal/entities"
)

type sessions struct {
	db      *sql.DB
	project string
	id      int64
}

type snapshot struct {
	Provider      string
	Model         string
	Effort        string
	History       []entities.Message
	Usage         entities.Usage
	ContextTokens int64
}

func openSessions(path string) (*sessions, error) {
	project, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL; CREATE TABLE IF NOT EXISTS sessions (id INTEGER PRIMARY KEY, project TEXT NOT NULL, data BLOB NOT NULL, updated INTEGER NOT NULL); CREATE TABLE IF NOT EXISTS models (provider TEXT NOT NULL, model TEXT NOT NULL, PRIMARY KEY (provider, model))`)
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

func (a *app) resume(id int64) {
	s := a.store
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
	a.hook("end", "resume")
	s.id = id
	a.agent.Restore(state.History)
	if state.Model != "" {
		a.useParams(state.Provider, state.Model, state.Effort)
	}
	a.mu.Lock()
	a.session, a.contextTokens = state.Usage, state.ContextTokens
	a.mu.Unlock()
	a.out, a.toolRows = nil, make(map[string]int)
	a.scroll, a.total = 0, 0
	for _, msg := range state.History {
		switch msg.Role {
		case entities.RoleUser:
			if b, ok := taskBlock(msg.Text); ok {
				a.add(b)
			} else {
				a.add(block{kind: "user", text: msg.Text})
			}
		case entities.RoleAssistant:
			if msg.Summary != "" {
				a.add(block{kind: "thinking", text: msg.Summary})
			}
			a.add(block{kind: "agent", text: msg.Text, turn: msg.Turn})
			for _, call := range msg.Calls {
				a.toolRows[call.ID] = len(a.out)
				a.add(block{kind: "tool", name: call.Name, output: -1})
			}
		case entities.RoleTool:
			if row, ok := a.toolRows[msg.CallID]; ok {
				a.out[row].output = len(msg.Text)
				a.out[row].text = strings.Join(msg.Ops, "\n")
			}
		}
	}
	a.add(block{kind: "status", text: "Session resumed."})
	a.hook("start", "resume")
}

func (a *app) save() { a.Checkpoint(a.agent.History()) }

func (a *app) Checkpoint(history []entities.Message) {
	a.mu.Lock()
	state := snapshot{Provider: a.params.Provider.Name, Model: a.params.Model, Effort: a.params.Effort, History: history, Usage: a.session, ContextTokens: a.contextTokens}
	a.mu.Unlock()
	if err := a.store.save(state); err != nil {
		a.add(block{kind: "error", text: "Save failed: " + err.Error()})
	}
}
