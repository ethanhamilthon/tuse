package config

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"tusev3/internal/entities"
)

type file struct {
	Default struct {
		Model    string
		Effort   string
		Provider string
	}
	Providers map[string]struct {
		Base  string
		Key   string
		Proto string
	}
	Systems map[string]struct {
		Text string
		File string
	}
	Completes map[string]entities.Complete
	UI        struct {
		Accent string
	}
	Code struct {
		MaxOutput int `toml:"max_output"`
		Timeout   int
	}
}

func Load(path string) (entities.Config, error) {
	var f file
	if _, err := toml.DecodeFile(path, &f); err != nil {
		return entities.Config{}, err
	}
	p, ok := f.Providers[f.Default.Provider]
	if !ok {
		return entities.Config{}, fmt.Errorf("provider %q not found", f.Default.Provider)
	}
	system, err := f.system()
	if err != nil {
		return entities.Config{}, err
	}
	code := entities.CodeParams{MaxOutput: cmp.Or(f.Code.MaxOutput, 4096), Timeout: cmp.Or(f.Code.Timeout, 30)}
	api := entities.ApiRequestParams{
		System: system,
		Model:  f.Default.Model,
		Effort: f.Default.Effort,
		Provider: entities.Provider{
			Base:  p.Base,
			Key:   expandEnv(p.Key),
			Proto: entities.Proto(p.Proto),
		},
	}
	ui := entities.UIParams{Accent: f.UI.Accent, Completes: f.Completes}
	return entities.Config{API: api, UI: ui, Code: code}, nil
}

func (f *file) system() (string, error) {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(f.Systems)) {
		s := f.Systems[name]
		if s.File != "" {
			b, err := os.ReadFile(s.File)
			if err != nil {
				return "", err
			}
			s.Text = string(b)
		}
		parts = append(parts, strings.TrimSpace(s.Text))
	}
	return strings.Join(parts, "\n\n"), nil
}

func expandEnv(s string) string {
	if name, ok := strings.CutPrefix(s, "$"); ok {
		return os.Getenv(name)
	}
	return s
}
