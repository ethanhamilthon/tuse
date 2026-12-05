package api

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go"
	anthropicoption "github.com/anthropics/anthropic-sdk-go/option"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"tusev3/internal/entities"
)

func Models(ctx context.Context, p entities.Provider) ([]string, error) {
	var ids []string
	if p.Proto == entities.ProtoMessages {
		client := anthropic.NewClient(anthropicoption.WithBaseURL(p.Base), anthropicoption.WithAPIKey(p.Key))
		iter := client.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
		for iter.Next() {
			ids = append(ids, iter.Current().ID)
		}
		return ids, iter.Err()
	}
	client := openai.NewClient(option.WithBaseURL(p.Base), option.WithAPIKey(p.Key))
	iter := client.Models.ListAutoPaging(ctx)
	for iter.Next() {
		ids = append(ids, iter.Current().ID)
	}
	return ids, iter.Err()
}
