package agent

import (
	"context"
	"encoding/json"
	"io"

	"tusev3/internal/entities"
)

type toolResult struct {
	Text, ImageURL string
}

type Tool struct {
	entities.Tool
	Run  func(ctx context.Context, args string, diff io.Writer) toolResult
	Show func(args string) string // one-line (or diff) summary for the UI
}

// Tools is the default tool set.
var Tools = []Tool{List, Read, Grep, Write, Patch, Append, Delete, Bash}

// newTool builds a Tool whose JSON args are decoded into T.
// All props are required (strict mode); optional ones use a nullable type.
func newTool[T any](name, desc string, props map[string]any, run func(context.Context, T) (string, error), show func(T) string) Tool {
	return newDiffTool(name, desc, props, func(ctx context.Context, p T, _ io.Writer) (string, error) { return run(ctx, p) }, show)
}

func newDiffTool[T any](name, desc string, props map[string]any, run func(context.Context, T, io.Writer) (string, error), show func(T) string) Tool {
	return newResultTool(name, desc, props, func(ctx context.Context, p T, diff io.Writer) (toolResult, error) {
		text, err := run(ctx, p, diff)
		return toolResult{Text: text}, err
	}, show)
}

func newResultTool[T any](name, desc string, props map[string]any, run func(context.Context, T, io.Writer) (toolResult, error), show func(T) string) Tool {
	required := make([]string, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return Tool{
		Tool: entities.Tool{
			Name:        name,
			Description: desc,
			Parameters: map[string]any{
				"type":                 "object",
				"properties":           props,
				"required":             required,
				"additionalProperties": false,
			},
		},
		Run: func(ctx context.Context, args string, diff io.Writer) toolResult {
			var p T
			if err := json.Unmarshal([]byte(args), &p); err != nil {
				return toolResult{Text: "error: " + err.Error()}
			}
			out, err := run(ctx, p, diff)
			if err != nil {
				out.Text += "error: " + err.Error()
			}
			return out
		},
		Show: func(args string) string {
			var p T
			if err := json.Unmarshal([]byte(args), &p); err != nil {
				return ""
			}
			return show(p)
		},
	}
}

func prop(typ any, desc string) map[string]any {
	return map[string]any{"type": typ, "description": desc}
}
