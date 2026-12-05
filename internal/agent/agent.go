package agent

import (
	"context"
	"errors"
	"iter"
	"slices"
	"sync"

	"tusev3/internal/entities"
)

type Client interface {
	Stream(ctx context.Context, req entities.Request) iter.Seq2[entities.Event, error]
	Models(ctx context.Context) ([]string, error)
}

type Tool interface {
	Spec() entities.ToolSpec
	Call(ctx context.Context, args string, report func(entities.Op)) entities.ToolOutput
	Configure(entities.CodeParams)
	Reset()
}

type Saver interface {
	Save(*entities.Session) error
	Rename(int64, string) error
	Inbox(int64) (string, []string, error)
}

var (
	ErrBusy     = errors.New("the agent is running; stop it first")
	ErrNoModel  = errors.New("no model selected; pick one with /models")
	errNoTarget = errors.New("unknown provider")
)

type Agent struct {
	mu          sync.Mutex
	cfg         entities.Config
	connect     func(entities.Provider) Client
	tools       []Tool
	saver       Saver
	sink        entities.Sink
	session     entities.Session
	queue       []entities.Message
	cancel      context.CancelCauseFunc
	titleCancel context.CancelFunc
	idle        *sync.Cond
	running     bool
	resetNotice bool
}

func New(cfg entities.Config, connect func(entities.Provider) Client, saver Saver, sink entities.Sink, tools ...Tool) *Agent {
	a := &Agent{cfg: cfg, connect: connect, saver: saver, sink: sink, tools: tools}
	a.idle = sync.NewCond(&a.mu)
	return a
}

func (a *Agent) Session() entities.Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.session
	s.History = slices.Clone(s.History)
	return s
}

func (a *Agent) Brief() entities.Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.session
	s.History = nil
	return s
}

func (a *Agent) Busy() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.running
}

func (a *Agent) Config() entities.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

func (a *Agent) Open(s entities.Session, reason entities.HookReason) {
	a.mu.Lock()
	a.cancelTitle()
	s.History = s.History.Repair()
	s.Effort = s.Effort.OrDefault()
	s.AttributeUsage()
	a.session = s
	a.resetNotice = len(s.History) > 0
	a.mu.Unlock()
	a.resetTools()
	a.sink(entities.SessionStarted{Reason: reason})
}

func (a *Agent) Close(reason entities.HookReason) {
	a.Stop()
	a.Wait()
	a.mu.Lock()
	a.cancelTitle()
	a.mu.Unlock()
	a.sink(entities.SessionEnded{Reason: reason})
}

func (a *Agent) Wait() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for a.running {
		a.idle.Wait()
	}
}

func (a *Agent) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.queue = nil
	if a.cancel != nil {
		a.cancel(entities.ErrStopped)
	}
}

func (a *Agent) SetModel(model entities.ModelRef, effort entities.Effort) {
	a.mu.Lock()
	a.session.Model, a.session.Effort = model, effort.OrDefault()
	a.save()
	a.mu.Unlock()
	a.sink(entities.ModelChanged{})
}

func (a *Agent) Rename(name string) {
	a.rename(name, nil)
}

func (a *Agent) rename(name string, titleCtx context.Context) {
	a.mu.Lock()
	if titleCtx != nil && titleCtx.Err() != nil {
		a.mu.Unlock()
		return
	}
	a.cancelTitle()
	old := a.session.Title()
	if a.session.ID != 0 {
		if err := a.saver.Rename(a.session.ID, name); err != nil {
			a.mu.Unlock()
			a.sink(entities.Failed{Err: err})
			return
		}
	}
	a.session.Name = name
	a.mu.Unlock()
	a.sink(entities.Renamed{Old: old, Automatic: titleCtx != nil})
}

func (a *Agent) Reload(cfg entities.Config) error {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return ErrBusy
	}
	a.cfg = cfg
	a.resetNotice = len(a.session.History) > 0
	a.mu.Unlock()
	for _, t := range a.tools {
		t.Configure(cfg.Code)
	}
	a.resetTools()
	return nil
}

func (a *Agent) Models(ctx context.Context, provider entities.Provider) ([]string, error) {
	return a.connect(provider).Models(ctx)
}

func (a *Agent) Export() string {
	s, cfg := a.Session(), a.Config()
	return s.Markdown(cfg.System, a.specs())
}

func (a *Agent) Task(t entities.Task) { a.Send(entities.TaskMessage(t)) }

func (a *Agent) Ask(ctx context.Context, text string, options []string, allowOwn bool) (string, error) {
	reply := make(chan string, 1)
	a.sink(entities.Asked{Question: entities.Question{Text: text, Options: options, AllowOwn: allowOwn, Reply: reply}})
	select {
	case answer := <-reply:
		return answer, nil
	case <-ctx.Done():
		return "", context.Cause(ctx)
	}
}

func (a *Agent) resetTools() {
	for _, t := range a.tools {
		t.Reset()
	}
}

func (a *Agent) specs() []entities.ToolSpec {
	specs := make([]entities.ToolSpec, len(a.tools))
	for i, t := range a.tools {
		specs[i] = t.Spec()
	}
	return specs
}

func (a *Agent) save() {
	if len(a.session.History) == 0 || a.saver == nil {
		return
	}
	if err := a.saver.Save(&a.session); err != nil {
		go a.sink(entities.Failed{Err: err})
	}
}
