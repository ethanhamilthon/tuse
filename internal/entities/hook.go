package entities

import "strings"

type HookEvent string

const (
	HookStart       HookEvent = "start"
	HookEnd         HookEvent = "end"
	HookUser        HookEvent = "user"
	HookAgent       HookEvent = "agent"
	HookRename      HookEvent = "rename"
	HookModelChange HookEvent = "model_change"
	HookCode        HookEvent = "code"
	HookTask        HookEvent = "task"
)

var HookEvents = []HookEvent{HookStart, HookEnd, HookUser, HookAgent, HookRename, HookModelChange, HookCode, HookTask}

type HookReason string

const (
	ReasonRun    HookReason = "run"
	ReasonNew    HookReason = "new"
	ReasonResume HookReason = "resume"
	ReasonQuit   HookReason = "quit"
)

type Hook struct {
	Name string
	On   HookEvent
	Run  string
}

type HookEnv struct {
	Event        HookEvent
	Reason       HookReason
	HookName     string
	Session      Session
	UserMessage  string
	AgentMessage string
	OldName      string
	Code         string
	Output       string
	Files        []string
}

var hookVars = []struct {
	name string
	get  func(HookEnv) string
}{
	{"TUSE_EVENT", func(e HookEnv) string { return string(e.Event) }},
	{"TUSE_REASON", func(e HookEnv) string { return string(e.Reason) }},
	{"TUSE_HOOK_NAME", func(e HookEnv) string { return e.HookName }},
	{"TUSE_SESSION_ID", func(e HookEnv) string { return e.Session.IDString() }},
	{"TUSE_SESSION_NAME", func(e HookEnv) string { return e.Session.Title() }},
	{"TUSE_SESSION_MODEL", func(e HookEnv) string { return e.Session.Model.String() }},
	{"TUSE_SESSION_EFFORT", func(e HookEnv) string { return string(e.Session.Effort) }},
	{"TUSE_USER_MESSAGE", func(e HookEnv) string { return e.UserMessage }},
	{"TUSE_AGENT_MESSAGE", func(e HookEnv) string { return e.AgentMessage }},
	{"TUSE_OLD_NAME", func(e HookEnv) string { return e.OldName }},
	{"TUSE_CODE", func(e HookEnv) string { return e.Code }},
	{"TUSE_OUTPUT", func(e HookEnv) string { return e.Output }},
	{"TUSE_FILES", func(e HookEnv) string { return strings.Join(e.Files, "\n") }},
}

func (e HookEnv) Environ() []string {
	out := make([]string, len(hookVars))
	for i, v := range hookVars {
		out[i] = v.name + "=" + v.get(e)
	}
	return out
}
