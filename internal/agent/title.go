package agent

import (
	"context"
	"strings"
	"time"

	"tusev3/internal/entities"
)

func (a *Agent) nameSession(ctx context.Context, prompt string) {
	req, client, err := a.request()
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	a.mu.Lock()
	if a.session.Name != "" {
		a.mu.Unlock()
		cancel()
		return
	}
	a.titleCancel = cancel
	a.mu.Unlock()
	req.Effort = entities.EffortLow
	req.System = "Write a 3–4 word session title describing the topic of the user prompt, in the same language as the prompt. Return only the title without quotes. Do not answer the prompt."
	req.Tools = nil
	req.History = entities.History{entities.UserMessage(prompt)}
	go func() {
		defer cancel()
		var title string
		for ev, err := range client.Stream(ctx, req) {
			if err != nil {
				return
			}
			if done, ok := ev.(entities.TurnDone); ok {
				title = done.Message.Text
			}
		}
		words := strings.Fields(strings.Trim(strings.TrimSpace(title), "\"«»"))
		if len(words) > 0 && ctx.Err() == nil {
			a.rename(strings.Join(words[:min(len(words), 4)], " "), ctx)
		}
	}()
}

func (a *Agent) cancelTitle() {
	if a.titleCancel != nil {
		a.titleCancel()
		a.titleCancel = nil
	}
}
