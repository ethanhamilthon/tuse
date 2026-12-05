package agent

import (
	"context"

	"tusev3/internal/entities"
)

type toolResult struct {
	Text   string
	Images []string
}

type Tool struct {
	entities.Tool
	Run  func(ctx context.Context, args string) toolResult
	Show func(args string) string
}

func Tools(cfg entities.CodeParams, bg Background) []Tool {
	return []Tool{Code(cfg, bg)}
}

func newTool(name, desc string, props map[string]any) entities.Tool {
	required := make([]string, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return entities.Tool{
		Name:        name,
		Description: desc,
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           props,
			"required":             required,
			"additionalProperties": false,
		},
	}
}
