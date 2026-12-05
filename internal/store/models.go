package store

func (s *Store) Models() (map[string][]string, error) {
	rows, err := s.db.Query(`SELECT provider, model FROM models ORDER BY provider, model`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var provider, model string
		if err := rows.Scan(&provider, &model); err != nil {
			return nil, err
		}
		out[provider] = append(out[provider], model)
	}
	return out, rows.Err()
}

func (s *Store) SetModels(provider string, ids []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM models WHERE provider=?`, provider); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO models(provider, model) VALUES (?, ?)`, provider, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
