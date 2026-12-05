package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"tusev3/internal/entities"
)

const projectFile = "AGENTS.md"

type file struct {
	Settings struct {
		LoadProject *bool `toml:"load_project"`
	}
	Providers map[string]struct {
		Base  string
		Key   string
		Proto string
	}
	Systems   map[string]entities.Complete
	Completes map[string]entities.Complete
	UI        struct {
		Accent    string
		DiffLines int `toml:"diff_lines"`
	}
	Code struct {
		MaxOutput int `toml:"max_output"`
		Timeout   int
	}
	Hooks map[string]struct {
		On  string
		Run string
	}
}

func Find(path string) string {
	if path != "" {
		return path
	}
	if _, err := os.Stat("tuse.toml"); err == nil {
		return "tuse.toml"
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "tuse.toml"
	}
	return filepath.Join(home, ".config", "tuse.toml")
}

func Load(path string) (entities.Config, error) {
	var f file
	meta, err := toml.DecodeFile(path, &f)
	if err != nil {
		return entities.Config{}, err
	}
	dir := filepath.Dir(path)
	system, err := f.system(dir)
	if err != nil {
		return entities.Config{}, err
	}
	for name, c := range f.Completes {
		f.Completes[name] = resolve(dir, c)
	}
	providers := f.providers(meta)
	if len(providers) == 0 {
		return entities.Config{}, errors.New("no providers configured")
	}
	hooks, err := f.hooks(meta)
	if err != nil {
		return entities.Config{}, err
	}
	return entities.Config{
		System:    system,
		Providers: providers,
		UI:        entities.UIParams{Accent: f.UI.Accent, DiffLines: cmp.Or(f.UI.DiffLines, 8), Completes: f.Completes},
		Code:      entities.CodeParams{MaxOutput: cmp.Or(f.Code.MaxOutput, 4096), Timeout: cmp.Or(f.Code.Timeout, 30)},
		Hooks:     hooks,
	}, nil
}

func (f *file) providers(meta toml.MetaData) []entities.Provider {
	var out []entities.Provider
	for _, key := range meta.Keys() {
		if len(key) != 2 || key[0] != "providers" {
			continue
		}
		p := f.Providers[key[1]]
		out = append(out, entities.Provider{
			Name:  key[1],
			Base:  p.Base,
			Key:   expandEnv(p.Key),
			Proto: entities.Proto(p.Proto),
		})
	}
	return out
}

func (f *file) hooks(meta toml.MetaData) ([]entities.Hook, error) {
	var out []entities.Hook
	for _, key := range meta.Keys() {
		if len(key) != 2 || key[0] != "hooks" {
			continue
		}
		h := f.Hooks[key[1]]
		if !slices.Contains([]string{"start", "end", "agent", "user"}, h.On) {
			return nil, fmt.Errorf("hook %q: unknown event %q", key[1], h.On)
		}
		out = append(out, entities.Hook{Name: key[1], On: h.On, Run: h.Run})
	}
	return out, nil
}

func (f *file) system(dir string) (string, error) {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(f.Systems)) {
		text, err := read(resolve(dir, f.Systems[name]))
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	if f.Settings.LoadProject == nil || *f.Settings.LoadProject {
		b, err := os.ReadFile(projectFile)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parts = append(parts, strings.TrimSpace(string(b)))
	}
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), "\n\n"), nil
}

func resolve(dir string, c entities.Complete) entities.Complete {
	if c.File != "" && !filepath.IsAbs(c.File) {
		c.File = filepath.Join(dir, c.File)
	}
	return c
}

func read(c entities.Complete) (string, error) {
	if c.File == "" {
		return strings.TrimSpace(c.Text), nil
	}
	b, err := os.ReadFile(c.File)
	return strings.TrimSpace(string(b)), err
}

func expandEnv(s string) string {
	if name, ok := strings.CutPrefix(s, "$"); ok {
		return os.Getenv(name)
	}
	return s
}
