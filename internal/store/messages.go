package store

import (
	"cmp"
	"database/sql"
	"fmt"
	"slices"
	"time"
)

func affected(id int64, r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err == nil && n == 0 {
		return fmt.Errorf("session %d not found", id)
	}
	return err
}

func (s *Store) Enqueue(id int64, text string) error {
	r, err := s.db.Exec(`INSERT INTO messages(session_id,text) SELECT id,? FROM sessions WHERE id=?`, text, id)
	return affected(id, r, err)
}

func (s *Store) Rename(id int64, name string) error {
	r, err := s.db.Exec(`UPDATE sessions SET name=?, updated=? WHERE id=?`, name, time.Now().UnixMilli(), id)
	return affected(id, r, err)
}

func (s *Store) Inbox(id int64) (string, []string, error) {
	var name string
	var pending bool
	err := s.db.QueryRow(`SELECT name, EXISTS(SELECT 1 FROM messages WHERE session_id=?) FROM sessions WHERE id=?`, id, id).Scan(&name, &pending)
	if err != nil || !pending {
		return name, nil, err
	}
	rows, err := s.db.Query(`DELETE FROM messages WHERE session_id=? RETURNING id,text`, id)
	if err != nil {
		return name, nil, err
	}
	defer rows.Close()
	type entry struct {
		id   int64
		text string
	}
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.id, &e.text); err != nil {
			return name, nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return name, nil, err
	}
	slices.SortFunc(entries, func(a, b entry) int { return cmp.Compare(a.id, b.id) })
	var texts []string
	for _, e := range entries {
		texts = append(texts, e.text)
	}
	return name, texts, nil
}
