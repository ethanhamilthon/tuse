package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"tusev3/internal/entities"
)

type done struct {
	err     error
	stopped bool
}

type turnBoundary chan entities.Message

func (a *app) steering() entities.Message {
	reply := make(turnBoundary, 1)
	a.post(reply)
	select {
	case prompt := <-reply:
		return prompt
	case <-a.ctx.Done():
		return entities.Message{}
	}
}

func (a *app) takePending() entities.Message {
	prompt := a.pending
	if prompt.Text != "" {
		a.pending = entities.Message{}
		if len(a.input) > 0 {
			a.accept(strings.TrimSpace(string(a.input)))
		} else {
			a.accept(prompt.Text)
		}
	}
	return prompt
}

func (a *app) accept(prompt string) {
	a.editor = editor{}
	a.selected, a.scroll = 0, 0
	a.add(block{kind: "user", text: prompt})
}

func (a *app) run(prompt entities.Message) {
	a.busy = true
	a.start = time.Now()
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	stop := make(chan struct{})
	a.wg.Go(func() {
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("agent panicked: %v", r)
			}
			close(stop)
			a.post(done{err, ctx.Err() != nil})
		}()
		_, err = a.agent.Run(ctx, prompt, a.steering)
	})
	a.wg.Go(func() { a.tick(stop) })
}

func (a *app) stop() {
	if a.busy {
		a.cancel()
	}
}

func (a *app) nextPrompt() entities.Message {
	parts := a.tasks
	a.tasks = nil
	prompt := a.takePending()
	if prompt.Text != "" {
		parts = append(parts, prompt.Text)
	}
	prompt.Text = strings.Join(parts, "\n\n")
	return prompt
}

func (a *app) markAnswer() {
	history := a.agent.History()
	if len(history) == 0 || history[len(history)-1].Turn == nil {
		return
	}
	turn := history[len(history)-1].Turn
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := len(a.out) - 1; i >= 0; i-- {
		switch a.out[i].kind {
		case "agent":
			a.out[i].turn = turn
			return
		case "user", "tool":
			a.out = append(a.out, block{kind: "agent", turn: turn})
			return
		}
	}
}
