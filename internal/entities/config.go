package entities

import "time"

type Snippet struct {
	Mode []string
	Text string
	File string
}

type CodeParams struct {
	MaxOutput int
	Timeout   int
}

func (c CodeParams) TimeoutDuration() time.Duration { return time.Duration(c.Timeout) * time.Second }

type UIParams struct {
	Accent    string
	DiffLines int
}

type Config struct {
	Env         map[string]string
	System      string
	Models      map[string]ModelInfo
	ScopeModels []string
	Providers   []Provider
	Completes   map[string]Snippet
	Code        CodeParams
	UI          UIParams
	Hooks       []Hook
}

func (c Config) Provider(name string) (Provider, bool) {
	for _, p := range c.Providers {
		if p.Name == name {
			return p, true
		}
	}
	return Provider{}, false
}

const (
	CodeTool = "code"
	CodeArg  = "code"
)

type ToolSpec struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type Request struct {
	System  string
	Model   string
	Effort  Effort
	Tools   []ToolSpec
	History History
}
