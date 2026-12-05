package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"tusev3/internal/entities"
)

func (a *Agent) Send(m entities.Message) {
	a.send([]entities.Message{m})
}

func (a *Agent) send(msgs []entities.Message) {
	for i := range msgs {
		msgs[i].Role = entities.RoleUser
	}
	a.mu.Lock()
	if a.resetNotice {
		msgs = append([]entities.Message{entities.NoticeMessage(entities.VMResetText)}, msgs...)
		a.resetNotice = false
	}
	a.mu.Unlock()
	a.reportInbox(msgs)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running {
		a.queue = append(a.queue, msgs...)
		return
	}
	ctx, cancel := context.WithCancelCause(context.Background())
	a.running, a.cancel = true, cancel
	go a.run(ctx, msgs)
}

func (a *Agent) run(ctx context.Context, first []entities.Message) {
	err := a.loop(ctx, first)
	if errors.Is(context.Cause(ctx), entities.ErrStopped) {
		err = entities.ErrStopped
	}
	a.mu.Lock()
	a.session.History = a.session.History.Repair()
	a.save()
	a.running, a.cancel, a.queue = false, nil, nil
	a.idle.Broadcast()
	a.mu.Unlock()
	a.sink(entities.RunFinished{Err: err})
}

func (a *Agent) loop(ctx context.Context, first []entities.Message) error {
	start := time.Now()
	var total entities.Usage
	a.mu.Lock()
	unnamed := a.session.Name == "" && len(a.session.History) == 0
	a.mu.Unlock()
	a.append(first...)
	if unnamed {
		for _, m := range first {
			if m.IsPrompt() {
				a.nameSession(ctx, m.Prompt())
				break
			}
		}
	}
	if msgs := a.inbox(); len(msgs) > 0 {
		a.reportInbox(msgs)
		a.append(msgs...)
	}
	for {
		req, client, err := a.request()
		if err != nil {
			return err
		}
		msg, usage, err := a.turn(ctx, client, req)
		a.Config().Models[req.Model].Price(&usage)
		total.Add(usage)
		a.record(msg, usage, err)
		if err != nil {
			return err
		}
		if len(msg.Calls) > 0 {
			a.runCalls(ctx, msg.Calls)
		}
		if ctx.Err() == nil {
			if msgs := a.inbox(); len(msgs) > 0 {
				a.send(msgs)
			}
		}
		queued, done := a.next(len(msg.Calls) > 0)
		if done {
			msg.Stats = &entities.Stats{Secs: int(time.Since(start).Seconds()), Usage: total}
			a.finish(msg)
			return nil
		}
		for _, m := range queued {
			a.append(m)
		}
	}
}

func (a *Agent) request() (entities.Request, Client, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.session
	if s.Model.IsZero() {
		return entities.Request{}, nil, ErrNoModel
	}
	p, ok := a.cfg.Provider(s.Model.Provider)
	if !ok {
		return entities.Request{}, nil, fmt.Errorf("%w %q", errNoTarget, s.Model.Provider)
	}
	req := entities.Request{System: a.cfg.System, Model: s.Model.Name, Effort: s.Effort, Tools: a.specs(), History: slices.Clone(s.History)}
	return req, a.connect(p), nil
}

func (a *Agent) turn(ctx context.Context, client Client, req entities.Request) (entities.Message, entities.Usage, error) {
	var msg entities.Message
	var usage entities.Usage
	for ev, err := range client.Stream(ctx, req) {
		if err != nil {
			return msg, usage, err
		}
		if done, ok := ev.(entities.TurnDone); ok {
			msg, usage = done.Message, done.Usage
			continue
		}
		a.sink(ev)
	}
	return msg, usage, nil
}

func (a *Agent) record(msg entities.Message, usage entities.Usage, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.session.Usage.Add(usage)
	if usage.Context() > 0 {
		a.session.Context = usage.Context()
	}
	if err == nil || msg.Text != "" || msg.Thinking != nil {
		a.session.History = append(a.session.History, msg)
	}
	a.save()
}

func (a *Agent) append(msgs ...entities.Message) {
	a.mu.Lock()
	a.session.History = append(a.session.History, msgs...)
	a.save()
	a.mu.Unlock()
}

func (a *Agent) next(called bool) ([]entities.Message, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	queued := a.queue
	a.queue = nil
	return queued, !called && len(queued) == 0
}

func (a *Agent) finish(msg entities.Message) {
	a.mu.Lock()
	if n := len(a.session.History); n > 0 {
		a.session.History[n-1].Stats = msg.Stats
	}
	a.save()
	a.mu.Unlock()
	a.sink(entities.Answered{Message: msg})
}

func (a *Agent) runCalls(ctx context.Context, calls []entities.ToolCall) {
	results := make([]entities.Message, len(calls))
	var images []entities.Attachment
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, c := range calls {
		wg.Go(func() {
			out, ops := a.call(ctx, c)
			results[i] = entities.ToolMessage(c.ID, out, ops)
			mu.Lock()
			images = append(images, out.Attachments...)
			mu.Unlock()
			a.sink(entities.ToolDone{Call: c, Output: out, Ops: ops})
		})
	}
	wg.Wait()
	a.append(results...)
	if len(images) > 0 {
		a.append(entities.Message{Role: entities.RoleUser, Attachments: images})
	}
}

func (a *Agent) call(ctx context.Context, c entities.ToolCall) (out entities.ToolOutput, ops []entities.Op) {
	a.sink(entities.ToolRunning{Call: c})
	defer func() {
		if r := recover(); r != nil {
			out = entities.ToolOutput{Text: fmt.Sprintf("tool panicked: %v", r)}
		}
	}()
	i := slices.IndexFunc(a.tools, func(t Tool) bool { return t.Spec().Name == c.Name })
	if i < 0 {
		return entities.ToolOutput{Text: fmt.Sprintf("unknown tool %q", c.Name)}, nil
	}
	var mu sync.Mutex
	out = a.tools[i].Call(ctx, c.Args, func(op entities.Op) {
		mu.Lock()
		ops = append(ops, op)
		mu.Unlock()
		a.sink(entities.OpDone{CallID: c.ID, Op: op})
	})
	return out, ops
}
