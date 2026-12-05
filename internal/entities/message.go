package entities

import (
	"encoding/json"
	"maps"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type Message struct {
	Role        Role
	Text        string       `json:",omitempty"`
	Typed       string       `json:",omitempty"`
	Thinking    *Thinking    `json:",omitempty"`
	Calls       []ToolCall   `json:",omitempty"`
	Result      *ToolResult  `json:",omitempty"`
	Attachments []Attachment `json:",omitempty"`
	Task        *Task        `json:",omitempty"`
	Notice      bool         `json:",omitempty"`
	Stats       *Stats       `json:",omitempty"`
}

type Thinking struct {
	Text   string
	Opaque []byte `json:",omitempty"`
}

type ToolCall struct {
	ID   string
	Name string
	Args string
}

type ToolResult struct {
	CallID string
	Ops    []Op `json:",omitempty"`
}

type ToolOutput struct {
	Text        string
	Attachments []Attachment
}

type Attachment struct {
	Mime string
	Data string
}

func (a Attachment) DataURL() string { return "data:" + a.Mime + ";base64," + a.Data }

type Usage struct {
	In, Out, Cached int64
	ByModel         map[string]Usage `json:",omitempty"`
	CacheUnknown    bool             `json:",omitempty"`
}

func (u *Usage) Add(model string, v Usage) {
	byModel := maps.Clone(u.ByModel)
	if byModel == nil {
		byModel = make(map[string]Usage)
	}
	counts := byModel[model]
	counts.add(v)
	byModel[model] = counts
	u.ByModel = byModel
	u.add(v)
}

func (u *Usage) add(v Usage) {
	u.In += v.In
	u.Out += v.Out
	u.Cached += v.Cached
	u.CacheUnknown = u.CacheUnknown || v.CacheUnknown
}

func (u Usage) Context() int64 { return u.In + u.Out }

type Stats struct {
	Secs  int
	Usage Usage
}

func UserMessage(text string) Message { return Message{Role: RoleUser, Text: text} }

func NoticeMessage(text string) Message { return Message{Role: RoleUser, Text: text, Notice: true} }

func TaskMessage(t Task) Message { return Message{Role: RoleUser, Text: t.Text(), Task: &t} }

func ToolMessage(callID string, out ToolOutput, ops []Op) Message {
	return Message{Role: RoleTool, Text: out.Text, Result: &ToolResult{CallID: callID, Ops: ops}}
}

func (m Message) Prompt() string {
	if m.Typed != "" {
		return m.Typed
	}
	return m.Text
}

func (m Message) IsPrompt() bool {
	return m.Role == RoleUser && m.Task == nil && !m.Notice && m.Text != ""
}

func (c ToolCall) Arg(name string) string {
	var args map[string]any
	_ = json.Unmarshal([]byte(c.Args), &args)
	s, _ := args[name].(string)
	return s
}
