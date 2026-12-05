package tui

import (
	"context"
	"strings"
	"time"

	"tusev3/internal/entities"
)

type done struct {
	err     error
	usage   entities.Usage
	stopped bool
}

type turnBoundary chan string

func (a *app) steering() string {
	reply := make(turnBoundary, 1)
	a.post(reply)
	select {
	case prompt := <-reply:
		return prompt
	case <-a.ctx.Done():
		return ""
	}
}

func (a *app) takePending() string {
	prompt := a.pending
	if prompt != "" {
		a.pending = ""
		if len(a.input) > 0 {
			a.accept(strings.TrimSpace(string(a.input)))
		} else {
			a.accept(prompt)
		}
	}
	return prompt
}

func (a *app) accept(prompt string) {
	a.editor = editor{}
	a.selected, a.scroll = 0, 0
	a.add(block{kind: "user", text: prompt})
}

func (a *app) run(prompt string) {
	a.busy = true
	a.start = time.Now()
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	stop := make(chan struct{})
	a.wg.Go(func() {
		usage, err := a.agent.Run(ctx, prompt, a.steering)
		close(stop)
		a.post(done{err, usage, ctx.Err() != nil})
	})
	a.wg.Go(func() { a.tick(stop) })
}

func (a *app) stop() {
	if a.busy {
		a.cancel()
	}
}

func (a *app) nextPrompt() string {
	parts := a.tasks
	a.tasks = nil
	if prompt := a.takePending(); prompt != "" {
		parts = append(parts, prompt)
	}
	return strings.Join(parts, "\n\n")
}
