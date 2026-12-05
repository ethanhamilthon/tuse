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
