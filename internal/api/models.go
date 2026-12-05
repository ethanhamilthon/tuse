package api

import (
	"context"
	"slices"

	"github.com/anthropics/anthropic-sdk-go"
	anthropicoption "github.com/anthropics/anthropic-sdk-go/option"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"tusev3/internal/entities"
)

func openaiClient(p entities.Provider) openai.Client {
	return openai.NewClient(option.WithBaseURL(p.Base), option.WithAPIKey(p.Key))
}

func anthropicClient(p entities.Provider) anthropic.Client {
	return anthropic.NewClient(anthropicoption.WithBaseURL(p.Base), anthropicoption.WithAPIKey(p.Key))
}

func openaiModels(ctx context.Context, p entities.Provider) ([]string, error) {
	var ids []string
	client := openaiClient(p)
	pages := client.Models.ListAutoPaging(ctx)
	for pages.Next() {
		ids = append(ids, pages.Current().ID)
	}
	slices.Sort(ids)
	return ids, pages.Err()
}

func anthropicModels(ctx context.Context, p entities.Provider) ([]string, error) {
	var ids []string
	client := anthropicClient(p)
	pages := client.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
	for pages.Next() {
		ids = append(ids, pages.Current().ID)
	}
	slices.Sort(ids)
	return ids, pages.Err()
}
