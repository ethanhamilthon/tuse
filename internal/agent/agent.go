package agent

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sync"

	"tusev3/internal/api"
	"tusev3/internal/entities"
)

type Output interface {
	io.Writer
	ToolCall(id, name, args string)
	ToolOutput(id string, bytes int)
	TurnUsage(entities.Usage)
	Checkpoint([]entities.Message)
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

func (a *Agent) Configure(params entities.ApiRequestParams) {
	params.Tools = a.params.Tools
	a.params = params
}

// Run handles one user prompt until the model stops calling tools.
// It returns the tokens spent across all requests of the prompt.
func (a *Agent) Run(ctx context.Context, prompt string, steering func() string) (total entities.Usage, err error) {
	a.history = append(a.history, entities.Message{Role: entities.RoleUser, Text: prompt})
	a.out.Checkpoint(a.history)
	for {
		called, u, err := api.Turn(ctx, &a.history, a.params, a.out, func(c entities.ToolCall, received int, final bool) {
			raw := c.Args
			if !final {
				raw = previewObject(raw)
			}
			a.out.ToolCall(c.ID, c.Name, a.ToolSummary(c.Name, raw))
		})
		if u != (entities.Usage{}) {
			a.out.TurnUsage(u)
		}
		total.Add(u)
		a.out.Checkpoint(a.history)
		if err != nil {
			return total, err
		}
		if called {
			a.runCalls(ctx, a.history[len(a.history)-1].Calls)
			a.out.Checkpoint(a.history)
		}
		if next := steering(); next != "" {
			a.history = append(a.history, entities.Message{Role: entities.RoleUser, Text: next})
			a.out.Checkpoint(a.history)
		} else if !called {
			return total, nil
		}
	}
}

func (a *Agent) runCalls(ctx context.Context, calls []entities.ToolCall) {
	results := make([]entities.Message, len(calls))
	images := make([][]string, len(calls))
	var wg sync.WaitGroup
	for i, c := range calls {
		wg.Go(func() {
			result := toolResult{Text: fmt.Sprintf("unknown tool %q", c.Name)}
			if t, ok := a.tools[c.Name]; ok {
				result = t.Run(ctx, c.Args)
			}
			results[i] = entities.Message{Role: entities.RoleTool, Text: result.Text, CallID: c.ID}
			images[i] = result.Images
			a.out.ToolOutput(c.ID, len(result.Text))
		})
	}
	wg.Wait()
	a.history = append(a.history, results...)
	if all := slices.Concat(images...); len(all) > 0 {
		a.history = append(a.history, entities.Message{Role: entities.RoleUser, Images: all})
	}
}

func (a *Agent) History() []entities.Message { return a.history }

func (a *Agent) Restore(history []entities.Message) { a.history = history }

func (a *Agent) ToolSummary(name, args string) string {
	if t, ok := a.tools[name]; ok {
		return t.Show(args)
	}
	return ""
}
