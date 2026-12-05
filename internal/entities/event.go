package entities

import "errors"

var ErrStopped = errors.New("stopped")

type Event interface{ event() }

type Sink func(Event)

type Question struct {
	Text     string
	Options  []string
	AllowOwn bool
	Reply    chan<- string
}

type (
	TextDelta     struct{ Text string }
	ThinkingDelta struct{ Text string }
	ToolStarted   struct{ ID, Name string }
	ToolArgsDelta struct {
		ID    string
		Bytes int
	}
	ToolRunning struct{ Call ToolCall }
	OpDone      struct {
		CallID string
		Op     Op
	}
	ToolDone struct {
		Call   ToolCall
		Output ToolOutput
		Ops    []Op
	}
	TurnDone struct {
		Message Message
		Usage   Usage
	}
	UserSent       struct{ Message Message }
	Answered       struct{ Message Message }
	RunFinished    struct{ Err error }
	Asked          struct{ Question Question }
	Failed         struct{ Err error }
	Notified       struct{ Text string }
	SessionStarted struct{ Reason HookReason }
	SessionEnded   struct{ Reason HookReason }
	Renamed        struct {
		Old       string
		Automatic bool
	}
	ModelChanged struct{}
)

func (TextDelta) event()      {}
func (ThinkingDelta) event()  {}
func (ToolStarted) event()    {}
func (ToolArgsDelta) event()  {}
func (ToolRunning) event()    {}
func (OpDone) event()         {}
func (ToolDone) event()       {}
func (TurnDone) event()       {}
func (UserSent) event()       {}
func (Answered) event()       {}
func (RunFinished) event()    {}
func (Asked) event()          {}
func (Failed) event()         {}
func (Notified) event()       {}
func (SessionStarted) event() {}
func (SessionEnded) event()   {}
func (Renamed) event()        {}
func (ModelChanged) event()   {}
