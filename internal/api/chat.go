package api

import (
	"context"
	"encoding/json"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"

	"tusev3/internal/entities"
)

var reasoningFields = []string{"reasoning_content", "reasoning"}

func chatTurn(ctx context.Context, p entities.Provider, req entities.Request, emit emitFunc) (entities.Message, entities.Usage, error) {
	params := openai.ChatCompletionNewParams{
		Model:           req.Model,
		ReasoningEffort: shared.ReasoningEffort(req.Effort),
		StreamOptions:   openai.ChatCompletionStreamOptionsParam{IncludeUsage: openai.Bool(true)},
	}
	if req.System != "" {
		params.Messages = append(params.Messages, openai.SystemMessage(req.System))
	}
	for _, m := range req.History {
		params.Messages = append(params.Messages, toChat(m))
	}
	for _, t := range req.Tools {
		params.Tools = append(params.Tools, openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  t.Parameters,
			Strict:      openai.Bool(true),
		}))
	}
	client := openaiClient(p)
	stream := client.Chat.Completions.NewStreaming(ctx, params)
	defer stream.Close()

	var msg entities.Message
	var usage entities.Usage
	var calls []entities.ToolCall
	text, reasoning := streams(emit)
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
		for _, key := range reasoningFields {
			var s string
			if f, ok := d.JSON.ExtraFields[key]; ok && json.Unmarshal([]byte(f.Raw()), &s) == nil && s != "" {
				reasoning.add(s)
				break
			}
		}
		text.add(d.Content)
		for _, tc := range d.ToolCalls {
			for int(tc.Index) >= len(calls) {
				calls = append(calls, entities.ToolCall{})
			}
			c := &calls[tc.Index]
			if c.ID == "" && tc.ID != "" {
				c.ID, c.Name = tc.ID, tc.Function.Name
				emit(entities.ToolStarted{ID: c.ID, Name: c.Name})
			}
			c.Args += tc.Function.Arguments
			emit.args(c.ID, tc.Function.Arguments)
		}
	}
	msg.Calls = calls
	msg.Text, msg.Thinking = text.String(), thinking(reasoning.String(), nil)
	return msg, usage, stream.Err()
}

func toChat(m entities.Message) openai.ChatCompletionMessageParamUnion {
	switch m.Role {
	case entities.RoleTool:
		return openai.ToolMessage(m.Text, m.Result.CallID)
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
	}
	if len(m.Attachments) == 0 {
		return openai.UserMessage(m.Text)
	}
	var parts []openai.ChatCompletionContentPartUnionParam
	if m.Text != "" {
		parts = append(parts, openai.TextContentPart(m.Text))
	}
	for _, a := range m.Attachments {
		parts = append(parts, openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{URL: a.DataURL()}))
	}
	return openai.UserMessage(parts)
}
