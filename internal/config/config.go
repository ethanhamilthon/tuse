package config

import (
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
}

// Load reads a tuse.toml and returns the API request and UI params it describes.
func Load(path string) (entities.ApiRequestParams, entities.UIParams, error) {
	var f file
	if _, err := toml.DecodeFile(path, &f); err != nil {
		return entities.ApiRequestParams{}, entities.UIParams{}, err
	}
	p, ok := f.Providers[f.Default.Provider]
	if !ok {
		return entities.ApiRequestParams{}, entities.UIParams{}, fmt.Errorf("provider %q not found", f.Default.Provider)
	}
	system, err := f.system()
	if err != nil {
		return entities.ApiRequestParams{}, entities.UIParams{}, err
	}
	return entities.ApiRequestParams{
		System: system,
		Model:  f.Default.Model,
		Effort: f.Default.Effort,
		Provider: entities.Provider{
			Base:  p.Base,
			Key:   expandEnv(p.Key),
			Proto: entities.Proto(p.Proto),
		},
	}, entities.UIParams{Accent: f.UI.Accent, Completes: f.Completes}, nil
}

// system joins all [systems.*] prompts, sorted by name.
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

// expandEnv resolves "$NAME" to the environment variable NAME.
func expandEnv(s string) string {
	if name, ok := strings.CutPrefix(s, "$"); ok {
		return os.Getenv(name)
	}
	return s
}
