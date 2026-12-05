package tui

import (
	"slices"

	"tusev3/internal/entities"
)

var efforts = []string{"low", "medium", "high"}

func (s *sessions) lastParams() (provider, model, effort string) {
	s.db.QueryRow(`SELECT json_extract(data, '$.Provider'), json_extract(data, '$.Model'), coalesce(json_extract(data, '$.Effort'), '') FROM sessions WHERE json_extract(data, '$.Model') IS NOT NULL ORDER BY project=? DESC, updated DESC, id DESC LIMIT 1`, s.project).Scan(&provider, &model, &effort)
	return
}

func (a *app) useParams(provider, model, effort string) {
	i := slices.IndexFunc(a.providers, func(p entities.Provider) bool {
		return p.Name == provider && slices.Contains(p.Models, model)
	})
	if i < 0 {
		i = slices.IndexFunc(a.providers, func(p entities.Provider) bool { return len(p.Models) > 0 })
		model = a.providers[i].Models[0]
	}
	if !slices.Contains(efforts, effort) {
		effort = "medium"
	}
	a.params = entities.ApiRequestParams{System: a.system, Model: model, Effort: effort, Provider: a.providers[i]}
	a.status = model + "/" + effort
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
	a.choices, a.selected = nil, 0
	for _, p := range a.providers {
		for _, m := range p.Models {
			if p.Name == a.params.Provider.Name && m == a.params.Model {
				a.selected = len(a.choices)
			}
			a.choices = append(a.choices, choice{p.Name + "/" + m, func() { a.switchParams(p.Name, m, a.params.Effort) }})
		}
	}
}

func (a *app) pickEffort() {
	a.choices, a.selected = nil, max(0, slices.Index(efforts, a.params.Effort))
	for _, e := range efforts {
		a.choices = append(a.choices, choice{e, func() { a.switchParams(a.params.Provider.Name, a.params.Model, e) }})
	}
}
