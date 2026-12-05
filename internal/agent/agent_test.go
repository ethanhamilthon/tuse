package agent

import (
	"context"
	"testing"
	"time"

	"tusev3/internal/entities"
)

func TestRunCallsOverlapsAndPreservesOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	second := make(chan struct{})
	a := &Agent{out: nopOutput{}, tools: map[string]Tool{"probe": {Run: func(ctx context.Context, arg string, _ func(string)) toolResult {
		if arg == "first" {
			select {
			case <-second:
			case <-ctx.Done():
				return toolResult{Text: "timed out waiting for second call"}
			}
		} else {
			close(second)
		}
		return toolResult{Text: arg}
	}}}}
	calls := []entities.ToolCall{{ID: "1", Name: "probe", Args: "first"}, {ID: "2", Name: "probe", Args: "second"}}
	a.runCalls(ctx, calls)
	if len(a.history) != len(calls) {
		t.Fatalf("got %d results, want %d", len(a.history), len(calls))
	}
	for i, c := range calls {
		if got := a.history[i]; got.CallID != c.ID || got.Text != c.Args {
			t.Errorf("result %d: got %+v, want %s for call %s", i, got, c.Args, c.ID)
		}
	}
}

type nopOutput struct{}

func (nopOutput) Write(p []byte) (int, error)   { return len(p), nil }
func (nopOutput) ToolCall(_, _ string)          {}
func (nopOutput) ToolOp(_, _ string)            {}
func (nopOutput) ToolOutput(string, int)        {}
func (nopOutput) TurnUsage(entities.Usage)      {}
func (nopOutput) Checkpoint([]entities.Message) {}
