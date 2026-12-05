package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"tusev3/internal/entities"
)

const schema = `
PRAGMA busy_timeout=5000;
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
CREATE TABLE IF NOT EXISTS sessions (
	id INTEGER PRIMARY KEY,
	cwd TEXT NOT NULL,
	name TEXT NOT NULL,
	model TEXT NOT NULL,
	effort TEXT NOT NULL,
	updated INTEGER NOT NULL,
	data BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS messages (
 id INTEGER PRIMARY KEY,
 session_id INTEGER NOT NULL,
 text TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS messages_session ON messages(session_id);
CREATE TABLE IF NOT EXISTS models (
	provider TEXT NOT NULL,
	model TEXT NOT NULL,
	PRIMARY KEY (provider, model)
);`

const (
	columns     = `id, cwd, name, model, effort, updated`
	selectFull  = `SELECT ` + columns + `, data FROM sessions `
	selectBrief = `SELECT ` + columns + `, '{}' FROM sessions `
)

type Store struct{ db *sql.DB }

type payload struct {
	History entities.History
	Usage   entities.Usage
	Context int64
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Save(session *entities.Session) error {
	data, err := json.Marshal(payload{session.History, session.Usage, session.Context})
	if err != nil {
		return err
	}
	session.Updated = time.Now()
	args := []any{session.Cwd, session.Title(), session.Model.String(), string(session.Effort), session.Updated.UnixMilli(), data}
	if session.ID != 0 {
		_, err = s.db.Exec(`UPDATE sessions SET cwd=?, name=CASE WHEN name='' THEN ? ELSE name END, model=?, effort=?, updated=?, data=? WHERE id=?`, append(args, session.ID)...)
		return err
	}
	result, err := s.db.Exec(`INSERT INTO sessions(cwd, name, model, effort, updated, data) VALUES (?,?,?,?,?,?)`, args...)
	if err == nil {
		session.ID, err = result.LastInsertId()
	}
	return err
}

func (s *Store) Last(cwd string) (entities.Session, bool, error) {
	return s.one(selectFull+`ORDER BY cwd=? DESC, updated DESC, id DESC LIMIT 1`, cwd)
}

func (s *Store) LastIn(cwd string) (entities.Session, bool, error) {
	return s.one(selectFull+`WHERE cwd=? ORDER BY updated DESC, id DESC LIMIT 1`, cwd)
}

func (s *Store) Load(id int64) (entities.Session, bool, error) {
	return s.one(selectFull+`WHERE id=?`, id)
}

func (s *Store) Sessions(cwd string) ([]entities.Session, error) {
	rows, err := s.db.Query(selectBrief+`WHERE cwd=? ORDER BY updated DESC, id DESC`, cwd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entities.Session
	for rows.Next() {
		session, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, session)
	}
	return out, rows.Err()
}

func (s *Store) one(query string, args ...any) (entities.Session, bool, error) {
	session, err := scan(s.db.QueryRow(query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return entities.Session{}, false, nil
	}
	return session, err == nil, err
}

type scanner interface{ Scan(...any) error }

func scan(row scanner) (entities.Session, error) {
	var session entities.Session
	var model, effort string
	var updated int64
	var data []byte
	if err := row.Scan(&session.ID, &session.Cwd, &session.Name, &model, &effort, &updated, &data); err != nil {
		return session, err
	}
	var p payload
	if err := json.Unmarshal(data, &p); err != nil {
		return session, err
	}
	session.Model, _ = entities.ParseModelRef(model)
	session.Effort = entities.Effort(effort).OrDefault()
	session.Updated = time.UnixMilli(updated)
	session.History, session.Usage, session.Context = p.History, p.Usage, p.Context
	return session, nil
}
