package entities

import (
	"slices"
	"strings"
)

type Proto string

const (
	ProtoResponses Proto = "responses"
	ProtoChat      Proto = "chat"
	ProtoMessages  Proto = "messages"
)

var Protos = []Proto{ProtoResponses, ProtoChat, ProtoMessages}

type Effort string

const (
	EffortLow     Effort = "low"
	EffortMedium  Effort = "medium"
	EffortHigh    Effort = "high"
	DefaultEffort        = EffortMedium
)

var Efforts = []Effort{EffortLow, EffortMedium, EffortHigh}

func ParseEffort(s string) (Effort, bool) {
	e := Effort(strings.ToLower(strings.TrimSpace(s)))
	return e, slices.Contains(Efforts, e)
}

func (e Effort) OrDefault() Effort {
	if slices.Contains(Efforts, e) {
		return e
	}
	return DefaultEffort
}

type Provider struct {
	Name  string
	Base  string
	Key   string
	Proto Proto
}

type ModelRef struct {
	Provider string
	Name     string
}

const modelSep = "/"

func (m ModelRef) String() string {
	if m.IsZero() {
		return ""
	}
	return m.Provider + modelSep + m.Name
}

func (m ModelRef) IsZero() bool { return m.Name == "" }

func ParseModelRef(s string) (ModelRef, bool) {
	provider, name, ok := strings.Cut(strings.TrimSpace(s), modelSep)
	return ModelRef{provider, name}, ok && provider != "" && name != ""
}

type ModelInfo struct {
	ID          string
	Display     string
	In          *float64
	Out         *float64
	CacheRead   *float64 `toml:"cache_read"`
	ContextSize int64    `toml:"context_size"`
}

func (m ModelInfo) Price(u *Usage) {
	if m.In == nil && m.Out == nil && m.CacheRead == nil {
		return
	}
	cached := m.CacheRead
	if cached == nil {
		cached = m.In
	}
	cost := func(n int64, rate *float64) float64 {
		if rate == nil {
			return 0
		}
		return float64(n) * *rate / 1e6
	}
	u.Priced = true
	u.Spent = cost(u.In-u.Cached, m.In) + cost(u.Cached, cached) + cost(u.Out, m.Out)
}
