package entities

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message is one entry of the conversation history.
type Message struct {
	Images    []string `json:",omitempty"`
	Summary   string   `json:",omitempty"`
	Signature string   `json:",omitempty"` // messages: signature of the thinking block
	Role      Role
	Text      string     // user/assistant text or tool output
	Calls     []ToolCall // assistant: requested tool calls
	CallID    string     // tool: id of the call this output answers
	Ops       []string   `json:",omitempty"` // tool: file and shell operations for display
	Turn      *Turn      `json:",omitempty"` // assistant: stats of the prompt this message answered
}

type Turn struct {
	Secs  int
	Usage Usage
}

// Usage counts tokens spent on a request.
type Usage struct {
	In, Out, Cached int64
	CacheUnknown    bool
}

func (u *Usage) Add(v Usage) {
	u.In += v.In
	u.Out += v.Out
	u.Cached += v.Cached
	u.CacheUnknown = u.CacheUnknown || v.CacheUnknown
}

type ToolCall struct {
	ID   string
	Name string
	Args string // JSON
}

type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any // JSON Schema
}

type Proto string

const (
	ProtoResponses Proto = "responses"
	ProtoChat      Proto = "chat"
	ProtoMessages  Proto = "messages"
)

type Provider struct {
	Name  string
	Base  string
	Key   string
	Proto Proto
}

type ApiRequestParams struct {
	System   string
	Model    string
	Effort   string
	Provider Provider
	Tools    []Tool
}
type Complete struct {
	Text string
	File string
}

type CodeParams struct {
	MaxOutput int
	Timeout   int
}

type Config struct {
	System    string
	Providers []Provider
	UI        UIParams
	Code      CodeParams
	Hooks     []Hook
}

type Hook struct {
	Name, On, Run string
}

type UIParams struct {
	Completes map[string]Complete
	Accent    string // color name or "#rrggbb"
	DiffLines int
}
