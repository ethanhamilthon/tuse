package api

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"

	"tusev3/internal/entities"
)

func chatTurn(ctx context.Context, history []entities.Message, p entities.ApiRequestParams, w io.Writer, preview previewFunc) (entities.Message, entities.Usage, error) {
	client := openai.NewClient(option.WithBaseURL(p.Provider.Base), option.WithAPIKey(p.Provider.Key))
	params := openai.ChatCompletionNewParams{
		Model:           p.Model,
		ReasoningEffort: shared.ReasoningEffort(p.Effort),
		StreamOptions:   openai.ChatCompletionStreamOptionsParam{IncludeUsage: openai.Bool(true)},
	}
	if p.System != "" {
		params.Messages = append(params.Messages, openai.SystemMessage(p.System))
	}
	for _, m := range history {
		params.Messages = append(params.Messages, toChat(m))
	}
	for _, t := range p.Tools {
		params.Tools = append(params.Tools, openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  t.Parameters,
			Strict:      openai.Bool(true),
		}))
	}

	stream := client.Chat.Completions.NewStreaming(ctx, params)
	defer stream.Close()

	msg := entities.Message{Role: entities.RoleAssistant}
	var text, summary strings.Builder
	var usage entities.Usage
	var calls []*callPreview
	for stream.Next() {
		chunk := stream.Current()
		if chunk.JSON.Usage.Valid() {
			u := chunk.Usage
			usage = entities.Usage{
				In: u.PromptTokens, Out: u.CompletionTokens, Cached: u.PromptTokensDetails.CachedTokens,
				CacheUnknown: !u.PromptTokensDetails.JSON.CachedTokens.Valid(),
			}
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		d := chunk.Choices[0].Delta
		for _, key := range []string{"reasoning_content", "reasoning"} {
			var s string
			if f, ok := d.JSON.ExtraFields[key]; ok && json.Unmarshal([]byte(f.Raw()), &s) == nil && s != "" {
				summary.WriteString(s)
				thinking(w, s)
				break
			}
		}
		if d.Content != "" {
			text.WriteString(d.Content)
			io.WriteString(w, d.Content)
		}
		for _, tc := range d.ToolCalls {
			for int(tc.Index) >= len(calls) {
				calls = append(calls, &callPreview{})
			}
			c := calls[tc.Index]
			if tc.ID != "" {
				c.call.ID = tc.ID
			}
			if tc.Function.Name != "" {
				c.call.Name = tc.Function.Name
			}
			c.raw += tc.Function.Arguments
			preview(c.add(tc.Function.Arguments), c.received, false)
		}
	}
	for _, c := range calls {
		call := c.call
		call.Args = c.raw
		preview(call, len(call.Args), true)
		msg.Calls = append(msg.Calls, call)
	}
	msg.Text, msg.Summary = text.String(), summary.String()
	return msg, usage, stream.Err()
}

func toChat(m entities.Message) openai.ChatCompletionMessageParamUnion {
	switch m.Role {
	case entities.RoleTool:
		return openai.ToolMessage(m.Text, m.CallID)
	case entities.RoleAssistant:
		a := openai.ChatCompletionAssistantMessageParam{}
		if m.Text != "" {
			a.Content.OfString = openai.String(m.Text)
		}
		for _, c := range m.Calls {
			a.ToolCalls = append(a.ToolCalls, openai.ChatCompletionMessageToolCallUnionParam{OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
				ID:       c.ID,
				Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{Name: c.Name, Arguments: c.Args},
			}})
		}
		return openai.ChatCompletionMessageParamUnion{OfAssistant: &a}
	default:
		if len(m.Images) == 0 {
			return openai.UserMessage(m.Text)
		}
		var parts []openai.ChatCompletionContentPartUnionParam
		if m.Text != "" {
			parts = append(parts, openai.TextContentPart(m.Text))
		}
		for _, url := range m.Images {
			parts = append(parts, openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{URL: url}))
		}
		return openai.UserMessage(parts)
	}
}
