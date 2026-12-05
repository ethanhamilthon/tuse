package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

type environment map[string]string

var envName = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]*$")

func reference(s string) (string, bool) {
	name, ok := strings.CutPrefix(s, envPrefix)
	return name, ok && envName.MatchString(name)
}

func (env environment) expand(s string) string {
	if name, ok := reference(s); ok {
		if v, found := env[name]; found {
			return v
		}
		return os.Getenv(name)
	}
	return s
}

func (env environment) expandModes(modes []string) {
	for i, s := range modes {
		modes[i] = env.expand(s)
	}
}

func (env environment) resolve() error {
	done := map[string]bool{}
	var visit func(string) error
	visit = func(k string) error {
		if resolved, seen := done[k]; seen {
			if !resolved {
				return fmt.Errorf("cyclic environment reference at %q", k)
			}
			return nil
		}
		if !envName.MatchString(k) {
			return fmt.Errorf("invalid environment name %q", k)
		}
		done[k] = false
		if ref, ok := reference(env[k]); ok {
			if _, local := env[ref]; local && ref != k {
				if err := visit(ref); err != nil {
					return err
				}
				env[k] = env[ref]
			} else {
				env[k] = os.Getenv(ref)
			}
		}
		done[k] = true
		return nil
	}
	for k := range env {
		if err := visit(k); err != nil {
			return err
		}
	}
	return nil
}
