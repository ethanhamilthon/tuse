package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"tusev3/internal/entities"
)

type file struct {
	Env      environment
	Models   []entities.ModelInfo
	Settings struct {
		ScopeModels []string `toml:"scope_models"`
		LoadProject *bool    `toml:"load_project"`
	}
	Providers map[string]struct {
		Base  string
		Key   string
		Proto string
	}
	Systems   map[string]entities.Snippet
	Completes map[string]entities.Snippet
	UI        struct {
		Accent    string
		DiffLines int `toml:"diff_lines"`
	}
	Code struct {
		MaxOutput int `toml:"max_output"`
		Timeout   int
	}
	Hooks map[string]struct {
		On   string
		Run  string
		Mode []string
	}
}

func Find(path string) string {
	if path != "" {
		return path
	}
	if _, err := os.Stat(FileName); err == nil {
		return FileName
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return FileName
	}
	return filepath.Join(home, globalDir, FileName)
}

const (
	TUI      = "tui"
	Headless = "headless"
)

func enabled(modes []string, mode string, defaultOn bool) (bool, error) {
	if modes == nil {
		return defaultOn, nil
	}
	for _, m := range modes {
		if m != TUI && m != Headless {
			return false, fmt.Errorf("unknown mode %q", m)
		}
	}
	return slices.Contains(modes, mode), nil
}

func Load(path, mode string) (entities.Config, error) {
	var f file
	meta, err := toml.DecodeFile(path, &f)
	if err != nil {
		return entities.Config{}, err
	}
	if err := f.Env.resolve(); err != nil {
		return entities.Config{}, err
	}
	f.UI.Accent = f.Env.expand(f.UI.Accent)
	for table, snippets := range map[string]map[string]entities.Snippet{"systems": f.Systems, "completes": f.Completes} {
		for name, s := range snippets {
			s.Text, s.File = f.Env.expand(s.Text), f.Env.expand(s.File)
			f.Env.expandModes(s.Mode)
			snippets[name] = s
			ok, err := enabled(s.Mode, mode, true)
			if err != nil {
				return entities.Config{}, fmt.Errorf("%s.%s: %w", table, name, err)
			}
			if !ok {
				delete(snippets, name)
			}
		}
	}
	dir := filepath.Dir(path)
	system, err := f.system(dir)
	if err != nil {
		return entities.Config{}, err
	}
	for name, c := range f.Completes {
		f.Completes[name] = resolve(dir, c)
	}
	providers, err := f.providers(meta)
	if err != nil {
		return entities.Config{}, err
	}
	hooks, err := f.hooks(meta, mode)
	if err != nil {
		return entities.Config{}, err
	}
	models := map[string]entities.ModelInfo{}
	for _, m := range f.Models {
		m.ID, m.Display = f.Env.expand(m.ID), f.Env.expand(m.Display)
		if _, ok := models[m.ID]; ok || m.ID == "" {
			return entities.Config{}, fmt.Errorf("empty or duplicate model id %q", m.ID)
		}
		if m.ContextSize < 0 {
			return entities.Config{}, fmt.Errorf("negative context_size for %q", m.ID)
		}
		for _, rate := range []*float64{m.In, m.Out, m.CacheRead} {
			if rate != nil && (*rate < 0 || math.IsNaN(*rate) || math.IsInf(*rate, 0)) {
				return entities.Config{}, fmt.Errorf("invalid price for %q", m.ID)
			}
		}
		models[m.ID] = m
	}
	f.Env.expandModes(f.Settings.ScopeModels)
	return entities.Config{
		Models: models, ScopeModels: f.Settings.ScopeModels,
		Env:       f.Env,
		System:    system,
		Providers: providers,
		Completes: f.Completes,
		UI:        entities.UIParams{Accent: cmp.Or(f.UI.Accent, defaultAccent), DiffLines: cmp.Or(f.UI.DiffLines, defaultDiff)},
		Code:      entities.CodeParams{MaxOutput: cmp.Or(f.Code.MaxOutput, defaultOutput), Timeout: cmp.Or(f.Code.Timeout, defaultTimeout)},
		Hooks:     hooks,
	}, nil
}

func ordered(meta toml.MetaData, table string) []string {
	var names []string
	for _, key := range meta.Keys() {
		if len(key) == 2 && key[0] == table {
			names = append(names, key[1])
		}
	}
	return names
}

func (f *file) providers(meta toml.MetaData) ([]entities.Provider, error) {
	var out []entities.Provider
	for _, name := range ordered(meta, "providers") {
		p := f.Providers[name]
		proto := entities.Proto(f.Env.expand(p.Proto))
		if !slices.Contains(entities.Protos, proto) {
			return nil, fmt.Errorf("provider %q: unknown proto %q", name, p.Proto)
		}
		out = append(out, entities.Provider{Name: name, Base: f.Env.expand(p.Base), Key: f.Env.expand(p.Key), Proto: proto})
	}
	if len(out) == 0 {
		return nil, errors.New("no providers configured")
	}
	return out, nil
}

func (f *file) hooks(meta toml.MetaData, mode string) ([]entities.Hook, error) {
	var out []entities.Hook
	for _, name := range ordered(meta, "hooks") {
		h := f.Hooks[name]
		f.Env.expandModes(h.Mode)
		ok, err := enabled(h.Mode, mode, mode == TUI)
		if err != nil {
			return nil, fmt.Errorf("hook %q: %w", name, err)
		}
		if !ok {
			continue
		}
		on := entities.HookEvent(f.Env.expand(h.On))
		if !slices.Contains(entities.HookEvents, on) {
			return nil, fmt.Errorf("hook %q: unknown event %q", name, h.On)
		}
		out = append(out, entities.Hook{Name: name, On: on, Run: f.Env.expand(h.Run)})
	}
	return out, nil
}

func (f *file) system(dir string) (string, error) {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(f.Systems)) {
		text, err := Read(resolve(dir, f.Systems[name]))
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	if f.Settings.LoadProject == nil || *f.Settings.LoadProject {
		b, err := os.ReadFile(ProjectFile)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parts = append(parts, strings.TrimSpace(string(b)))
	}
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), systemSep), nil
}

func resolve(dir string, c entities.Snippet) entities.Snippet {
	if c.File != "" && !filepath.IsAbs(c.File) {
		c.File = filepath.Join(dir, c.File)
	}
	return c
}

func Read(c entities.Snippet) (string, error) {
	if c.File == "" {
		return strings.TrimSpace(c.Text), nil
	}
	b, err := os.ReadFile(c.File)
	return strings.TrimSpace(string(b)), err
}
