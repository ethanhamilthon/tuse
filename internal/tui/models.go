package tui

import (
	"cmp"
	"context"
	"slices"
	"time"

	"tusev3/internal/api"
	"tusev3/internal/entities"
)

var efforts = []string{"low", "medium", "high"}

type fetchedModels struct {
	provider string
	ids      []string
	err      error
}

func (s *sessions) lastParams() (provider, model, effort string) {
	s.db.QueryRow(`SELECT json_extract(data, '$.Provider'), json_extract(data, '$.Model'), coalesce(json_extract(data, '$.Effort'), '') FROM sessions WHERE json_extract(data, '$.Model') IS NOT NULL ORDER BY project=? DESC, updated DESC, id DESC LIMIT 1`, s.project).Scan(&provider, &model, &effort)
	return
}

func (s *sessions) models() (map[string][]string, error) {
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

func (s *sessions) saveModels(provider string, ids []string) error {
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

func (a *app) useParams(provider, model, effort string) {
	i := slices.IndexFunc(a.providers, func(p entities.Provider) bool { return p.Name == provider })
	if i < 0 || model == "" {
		i, model = 0, ""
		for j, p := range a.providers {
			if ids := a.models[p.Name]; len(ids) > 0 {
				i, model = j, ids[0]
				break
			}
		}
	}
	if !slices.Contains(efforts, effort) {
		effort = "medium"
	}
	a.params = entities.ApiRequestParams{System: a.system, Model: model, Effort: effort, Provider: a.providers[i]}
	a.status = cmp.Or(model, "no model") + "/" + effort
	if a.agent != nil {
		a.agent.Configure(a.params)
	}
}

func (a *app) switchParams(provider, model, effort string) {
	a.useParams(provider, model, effort)
	if a.store.id != 0 {
		a.save()
	}
}

func (a *app) pickModel() {
	a.picker = "models"
	a.modelChoices()
	for _, p := range a.providers {
		go func() {
			ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
			defer cancel()
			ids, err := api.Models(ctx, p)
			a.post(fetchedModels{p.Name, ids, err})
		}()
	}
}

func (a *app) modelChoices() {
	current := a.params.Provider.Name + "/" + a.params.Model
	if items := a.filtered(); a.selected < len(items) {
		current = items[a.selected].label
	}
	a.choices = nil
	for _, p := range a.providers {
		for _, m := range a.models[p.Name] {
			a.choices = append(a.choices, choice{p.Name + "/" + m, func() { a.switchParams(p.Name, m, a.params.Effort) }})
		}
	}
	a.selected = max(0, slices.IndexFunc(a.filtered(), func(c choice) bool { return c.label == current }))
}

func (a *app) modelsFetched(f fetchedModels) {
	if f.err != nil {
		a.add(block{kind: "error", text: "Models of " + f.provider + ": " + f.err.Error()})
		return
	}
	slices.Sort(f.ids)
	a.models[f.provider] = f.ids
	if err := a.store.saveModels(f.provider, f.ids); err != nil {
		a.add(block{kind: "error", text: "Saving models failed: " + err.Error()})
	}
	if a.picker == "models" {
		a.modelChoices()
	}
	if a.params.Model == "" {
		a.useParams(a.params.Provider.Name, "", a.params.Effort)
	}
}

func (a *app) pickEffort() {
	a.picker = "efforts"
	a.choices, a.selected = nil, max(0, slices.Index(efforts, a.params.Effort))
	for _, e := range efforts {
		a.choices = append(a.choices, choice{e, func() { a.switchParams(a.params.Provider.Name, a.params.Model, e) }})
	}
}
