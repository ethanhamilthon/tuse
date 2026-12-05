package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"tusev3/internal/agent"
	"tusev3/internal/entities"
)

func (a *app) hook(event, reason string, env ...string) {
	a.mu.Lock()
	params := a.params
	a.mu.Unlock()
	id := ""
	if a.store.id != 0 {
		id = fmt.Sprint(a.store.id)
	}
	env = append(env,
		"TUSE_EVENT="+event,
		"TUSE_REASON="+reason,
		"TUSE_SESSION_ID="+id,
		"TUSE_SESSION_NAME="+sessionName(a.agent.History()),
		"TUSE_SESSION_MODEL="+params.Provider.Name+"/"+params.Model,
		"TUSE_SESSION_EFFORT="+params.Effort,
	)
	for _, h := range a.hooks {
		if h.On != event {
			continue
		}
		a.wg.Go(func() { a.runHook(h, append(env, "TUSE_HOOK_NAME="+h.Name)) })
	}
}

func (a *app) runHook(h entities.Hook, env []string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(a.code.Timeout)*time.Second)
	defer cancel()
	r := agent.Sh(ctx, h.Run, ".", env...)
	if r.Exit != 0 {
		a.post(block{kind: "error", text: fmt.Sprintf("hook %s: exit %d\n%s%s", h.Name, r.Exit, r.Out, r.Err)})
	}
}

func sessionName(history []entities.Message) string {
	if len(history) == 0 {
		return ""
	}
	name := []rune(strings.Join(strings.Fields(history[0].Text), " "))
	return string(name[:min(len(name), 120)])
}

func lastAnswer(history []entities.Message) string {
	if len(history) == 0 || history[len(history)-1].Role != entities.RoleAssistant {
		return ""
	}
	return history[len(history)-1].Text
}
