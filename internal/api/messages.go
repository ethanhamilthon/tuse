package api

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"tusev3/internal/entities"
)

const (
	maxTokens     = 32000
	redactedMark  = "redacted:"
	emptyToolArgs = "{}"
)

func messagesTurn(ctx context.Context, p entities.Provider, req entities.Request, emit emitFunc) (entities.Message, entities.Usage, error) {
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: maxTokens,
		Thinking:  anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{Display: anthropic.ThinkingConfigAdaptiveDisplaySummarized}},
		Messages:  toMessages(req.History),
	}
	if req.Effort != "" {
		params.OutputConfig.Effort = anthropic.OutputConfigEffort(req.Effort)
	}
	if req.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: req.System}}
	}
	for _, t := range req.Tools {
		required, _ := t.Parameters["required"].([]string)
		params.Tools = append(params.Tools, anthropic.ToolUnionParam{OfTool: &anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{Properties: t.Parameters["properties"], Required: required},
		}})
	}
	client := anthropicClient(p)
	stream := client.Messages.NewStreaming(ctx, params)
	defer stream.Close()

	var msg entities.Message
	var usage entities.Usage
	var signature []byte
	calls := map[int64]*entities.ToolCall{}
	text, reasoning := streams(emit)
	for stream.Next() {
		ev := stream.Current()
		switch ev.Type {
		case "message_start":
			u := ev.Message.Usage
			usage = entities.Usage{In: u.InputTokens + u.CacheReadInputTokens + u.CacheCreationInputTokens, Cached: u.CacheReadInputTokens, Out: u.OutputTokens}
		case "message_delta":
			usage.Out = ev.Usage.OutputTokens
		case "content_block_start":
			b := ev.ContentBlock
			switch b.Type {
			case "tool_use":
				calls[ev.Index] = &entities.ToolCall{ID: b.ID, Name: b.Name}
				emit(entities.ToolStarted{ID: b.ID, Name: b.Name})
			case "redacted_thinking":
				signature = []byte(redactedMark + b.Data)
			}
		case "content_block_delta":
			d := ev.Delta
			switch d.Type {
			case "text_delta":
				text.add(d.Text)
			case "thinking_delta":
				reasoning.add(d.Thinking)
			case "signature_delta":
				signature = append(signature, d.Signature...)
			case "input_json_delta":
				if c := calls[ev.Index]; c != nil {
					c.Args += d.PartialJSON
					emit.args(c.ID, d.PartialJSON)
				}
			}
		case "content_block_stop":
			if c := calls[ev.Index]; c != nil {
				if c.Args == "" {
					c.Args = emptyToolArgs
				}
				msg.Calls = append(msg.Calls, *c)
			}
		}
	}
	msg.Text, msg.Thinking = text.String(), thinking(reasoning.String(), signature)
	return msg, usage, stream.Err()
}

func toMessages(history entities.History) []anthropic.MessageParam {
	var out []anthropic.MessageParam
	add := func(role anthropic.MessageParamRole, blocks ...anthropic.ContentBlockParamUnion) {
		if len(blocks) == 0 {
			return
		}
		if n := len(out); n > 0 && out[n-1].Role == role {
			out[n-1].Content = append(out[n-1].Content, blocks...)
			return
		}
		out = append(out, anthropic.MessageParam{Role: role, Content: blocks})
	}
	for _, m := range history {
		switch m.Role {
		case entities.RoleTool:
			result := anthropic.ToolResultBlockParam{ToolUseID: m.Result.CallID, Content: []anthropic.ToolResultBlockParamContentUnion{{OfText: &anthropic.TextBlockParam{Text: m.Text}}}}
			add(anthropic.MessageParamRoleUser, anthropic.ContentBlockParamUnion{OfToolResult: &result})
		case entities.RoleAssistant:
			add(anthropic.MessageParamRoleAssistant, assistantBlocks(m)...)
		default:
			var blocks []anthropic.ContentBlockParamUnion
			if m.Text != "" {
				blocks = append(blocks, anthropic.NewTextBlock(m.Text))
			}
			for _, a := range m.Attachments {
				blocks = append(blocks, anthropic.NewImageBlockBase64(a.Mime, a.Data))
			}
			add(anthropic.MessageParamRoleUser, blocks...)
		}
	}
	return out
}

func assistantBlocks(m entities.Message) []anthropic.ContentBlockParamUnion {
	var blocks []anthropic.ContentBlockParamUnion
	if t := m.Thinking; t != nil && len(t.Opaque) > 0 {
		if data, ok := strings.CutPrefix(string(t.Opaque), redactedMark); ok {
			blocks = append(blocks, anthropic.NewRedactedThinkingBlock(data))
		} else {
			blocks = append(blocks, anthropic.NewThinkingBlock(string(t.Opaque), t.Text))
		}
	}
	if m.Text != "" {
		blocks = append(blocks, anthropic.NewTextBlock(m.Text))
	}
	for _, c := range m.Calls {
		blocks = append(blocks, anthropic.NewToolUseBlock(c.ID, json.RawMessage(c.Args), c.Name))
	}
	return blocks
}
