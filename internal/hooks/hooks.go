package hooks

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"tusev3/internal/entities"
	"tusev3/internal/shell"
)

const cwd = "."

type Source interface {
	Config() entities.Config
	Session() entities.Session
}

type Runner struct {
	source Source
	report entities.Sink
	wg     sync.WaitGroup
}

func New(source Source, report entities.Sink) *Runner { return &Runner{source: source, report: report} }

func (r *Runner) Handle(ev entities.Event) {
	env, ok := envFor(ev)
	if !ok {
		return
	}
	cfg := r.source.Config()
	env.Session = r.source.Session()
	for _, h := range cfg.Hooks {
		if h.On != env.Event {
			continue
		}
		env.HookName = h.Name
		var vars []string
		for name, value := range cfg.Env {
			vars = append(vars, name+"="+value)
		}
		vars = append(vars, env.Environ()...)
		r.wg.Go(func() { r.run(h, vars, cfg.Code) })
	}
}

func (r *Runner) Wait() { r.wg.Wait() }

func (r *Runner) run(h entities.Hook, env []string, code entities.CodeParams) {
	ctx, cancel := context.WithTimeout(context.Background(), code.TimeoutDuration())
	defer cancel()
	res := shell.Run(ctx, h.Run, cwd, env...)
	if res.Exit != 0 {
		r.report(entities.Failed{Err: fmt.Errorf("hook %s: exit %d\n%s%s", h.Name, res.Exit, res.Out, res.Err)})
	}
}

func envFor(ev entities.Event) (entities.HookEnv, bool) {
	switch e := ev.(type) {
	case entities.SessionStarted:
		return entities.HookEnv{Event: entities.HookStart, Reason: e.Reason}, true
	case entities.SessionEnded:
		return entities.HookEnv{Event: entities.HookEnd, Reason: e.Reason}, true
	case entities.UserSent:
		if e.Message.Task != nil {
			return entities.HookEnv{Event: entities.HookTask, UserMessage: e.Message.Text}, true
		}
		return entities.HookEnv{Event: entities.HookUser, UserMessage: e.Message.Text}, e.Message.IsPrompt()
	case entities.Answered:
		return entities.HookEnv{Event: entities.HookAgent, AgentMessage: e.Message.Text}, true
	case entities.Renamed:
		return entities.HookEnv{Event: entities.HookRename, OldName: e.Old}, true
	case entities.ModelChanged:
		return entities.HookEnv{Event: entities.HookModelChange}, true
	case entities.ToolDone:
		return entities.HookEnv{Event: entities.HookCode, Code: e.Call.Arg(entities.CodeArg), Output: e.Output.Text, Files: files(e.Ops)}, e.Call.Name == entities.CodeTool
	}
	return entities.HookEnv{}, false
}

func files(ops []entities.Op) []string {
	var out []string
	for _, op := range ops {
		if op.TouchesFile() && !slices.Contains(out, op.Target) {
			out = append(out, op.Target)
		}
	}
	return out
}
