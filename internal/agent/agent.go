package agent

import (
	"context"
	"fmt"
	"io"
	"strings"

	"tusev3/internal/api"
	"tusev3/internal/entities"
)

type Output interface {
	io.Writer
	ToolCall(id, name, args string)
	ToolDiff(id, diff string)
	TurnUsage(entities.Usage)
}

// Agent runs the model in a loop, executing tool calls until it answers.
type Agent struct {
	params  entities.ApiRequestParams
	out     Output
	tools   map[string]Tool
	history []entities.Message
}

func New(params entities.ApiRequestParams, out Output, tools ...Tool) *Agent {
	a := &Agent{params: params, out: out, tools: map[string]Tool{}}
	for _, t := range tools {
		a.tools[t.Name] = t
		a.params.Tools = append(a.params.Tools, t.Tool)
	}
	return a
}

// Run handles one user prompt until the model stops calling tools.
// It returns the tokens spent across all requests of the prompt.
func (a *Agent) Run(ctx context.Context, prompt string, steering func() string) (total entities.Usage, err error) {
	a.history = append(a.history, entities.Message{Role: entities.RoleUser, Text: prompt})
	for {
		called, u, err := api.Turn(ctx, &a.history, a.params, a.out, func(c entities.ToolCall, received int, final bool) {
			raw := c.Args
			if !final {
				raw = previewObject(raw)
			}
			summary := a.ToolSummary(c.Name, raw)
			if !final && received > 0 && (c.Name == "write" || c.Name == "append" || c.Name == "patch") {
				summary = strings.TrimSpace(fmt.Sprintf("%s · %d B", summary, received))
			}
			a.out.ToolCall(c.ID, c.Name, summary)
		})
		if u != (entities.Usage{}) {
			a.out.TurnUsage(u)
		}
		total.Add(u)
		if err != nil {
			return total, err
		}
		if called {
			a.runCalls(ctx, a.history[len(a.history)-1].Calls)
		}
		if next := steering(); next != "" {
			a.history = append(a.history, entities.Message{Role: entities.RoleUser, Text: next})
		} else if !called {
			return total, nil
		}
	}
}

func (a *Agent) runCalls(ctx context.Context, calls []entities.ToolCall) {
	results := make([]entities.Message, len(calls))
	type completion struct{ id, diff string }
	completed := make(chan completion, len(calls))
	for i, c := range calls {
		go func() {
			var diff strings.Builder
			var result toolResult
			if t, ok := a.tools[c.Name]; ok {
				result = t.Run(ctx, c.Args, &diff)
			} else {
				result.Text = fmt.Sprintf("unknown tool %q", c.Name)
			}
			results[i] = entities.Message{Role: entities.RoleTool, Text: result.Text, ImageURL: result.ImageURL, CallID: c.ID}
			completed <- completion{c.ID, diff.String()}
		}()
	}
	for range calls {
		if c := <-completed; c.diff != "" {
			a.out.ToolDiff(c.id, c.diff)
		}
	}
	a.history = append(a.history, results...)
}

func (a *Agent) History() []entities.Message { return a.history }

func (a *Agent) Restore(history []entities.Message) { a.history = history }

func (a *Agent) ToolSummary(name, args string) string {
	if t, ok := a.tools[name]; ok {
		return t.Show(args)
	}
	return ""
}
