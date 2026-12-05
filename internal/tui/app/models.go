package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"tusev3/internal/entities"
	"tusev3/internal/tui/widget"
)

const (
	fetchTimeout = 30 * time.Second
	currentHint  = "current"
)

func (a *App) modelItems() []widget.Item {
	a.fetchModels()
	current := a.Agent.Brief().Model
	cfg := a.Agent.Config()
	var items []widget.Item
	for _, p := range cfg.Providers {
		for _, name := range a.models[p.Name] {
			if cfg.ScopeModels != nil && !slices.Contains(cfg.ScopeModels, name) {
				continue
			}
			ref := entities.ModelRef{Provider: p.Name, Name: name}
			item := widget.Item{Label: ref.String(), Current: ref == current}
			item.Hint = cfg.Models[name].Display
			if item.Current {
				item.Hint = strings.TrimSpace(item.Hint + " " + currentHint)
			}
			items = append(items, item)
		}
	}
	return items
}

func (a *App) fetchModels() {
	if a.fetched {
		return
	}
	a.fetched = true
	for _, p := range a.Agent.Config().Providers {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
			defer cancel()
			ids, err := a.Agent.Models(ctx, p)
			a.do(func() { a.modelsFetched(p, ids, err) })
		}()
	}
}

func (a *App) modelsFetched(p entities.Provider, ids []string, err error) {
	if err != nil {
		a.transcript.Error(fmt.Errorf("models of %s: %w", p.Name, err))
		return
	}
	a.models[p.Name] = ids
	if err := a.Store.SetModels(p.Name, ids); err != nil {
		a.transcript.Error(err)
	}
	if s := a.Agent.Brief(); s.Model.IsZero() && len(ids) > 0 {
		a.Agent.SetModel(entities.ModelRef{Provider: p.Name, Name: ids[0]}, s.Effort)
	}
	a.refresh()
}
