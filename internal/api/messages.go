package api

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"tusev3/internal/entities"
)

const maxTokens = 32000

func messagesTurn(ctx context.Context, history []entities.Message, p entities.ApiRequestParams, w io.Writer, preview previewFunc) (entities.Message, entities.Usage, error) {
	client := anthropic.NewClient(option.WithBaseURL(p.Provider.Base), option.WithAPIKey(p.Provider.Key))
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(p.Model),
		MaxTokens: maxTokens,
		Thinking:  anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{Display: anthropic.ThinkingConfigAdaptiveDisplaySummarized}},
	}
	if p.Effort != "" {
		params.OutputConfig.Effort = anthropic.OutputConfigEffort(p.Effort)
	}
	if p.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: p.System}}
	}
	params.Messages = toMessages(history)
	for _, t := range p.Tools {
		props := t.Parameters["properties"]
		required, _ := t.Parameters["required"].([]string)
		params.Tools = append(params.Tools, anthropic.ToolUnionParam{OfTool: &anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{Properties: props, Required: required},
		}})
	}

	stream := client.Messages.NewStreaming(ctx, params)
	defer stream.Close()

	msg := entities.Message{Role: entities.RoleAssistant}
	var text, summary strings.Builder
	var usage entities.Usage
	calls := map[int64]*callPreview{}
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
				c := &callPreview{call: entities.ToolCall{ID: b.ID, Name: b.Name}}
				calls[ev.Index] = c
				preview(c.add(""), 0, false)
			case "redacted_thinking":
				msg.Signature = "redacted:" + b.Data
			}
		case "content_block_delta":
			d := ev.Delta
			switch d.Type {
			case "text_delta":
				text.WriteString(d.Text)
				io.WriteString(w, d.Text)
			case "thinking_delta":
				summary.WriteString(d.Thinking)
				thinking(w, d.Thinking)
			case "signature_delta":
				msg.Signature += d.Signature
			case "input_json_delta":
				if c := calls[ev.Index]; c != nil {
					c.raw += d.PartialJSON
					preview(c.add(d.PartialJSON), c.received, false)
				}
			}
		case "content_block_stop":
			if c := calls[ev.Index]; c != nil {
				call := c.call
				call.Args = c.raw
				if call.Args == "" {
					call.Args = "{}"
				}
				preview(call, len(call.Args), true)
				msg.Calls = append(msg.Calls, call)
			}
		}
	}
	msg.Text, msg.Summary = text.String(), summary.String()
	return msg, usage, stream.Err()
}

func toMessages(history []entities.Message) []anthropic.MessageParam {
	var out []anthropic.MessageParam
	add := func(role anthropic.MessageParamRole, blocks ...anthropic.ContentBlockParamUnion) {
		if n := len(out); n > 0 && out[n-1].Role == role {
			out[n-1].Content = append(out[n-1].Content, blocks...)
			return
		}
		out = append(out, anthropic.MessageParam{Role: role, Content: blocks})
	}
	for _, m := range history {
		switch m.Role {
		case entities.RoleTool:
			result := anthropic.ToolResultBlockParam{ToolUseID: m.CallID, Content: []anthropic.ToolResultBlockParamContentUnion{{OfText: &anthropic.TextBlockParam{Text: m.Text}}}}
			add(anthropic.MessageParamRoleUser, anthropic.ContentBlockParamUnion{OfToolResult: &result})
		case entities.RoleAssistant:
			var blocks []anthropic.ContentBlockParamUnion
			if data, ok := strings.CutPrefix(m.Signature, "redacted:"); ok {
				blocks = append(blocks, anthropic.NewRedactedThinkingBlock(data))
			} else if m.Signature != "" {
				blocks = append(blocks, anthropic.NewThinkingBlock(m.Signature, m.Summary))
			}
			if m.Text != "" {
				blocks = append(blocks, anthropic.NewTextBlock(m.Text))
			}
			for _, c := range m.Calls {
				blocks = append(blocks, anthropic.NewToolUseBlock(c.ID, json.RawMessage(c.Args), c.Name))
			}
			if len(blocks) > 0 {
				add(anthropic.MessageParamRoleAssistant, blocks...)
			}
		default:
			var blocks []anthropic.ContentBlockParamUnion
			if m.Text != "" {
				blocks = append(blocks, anthropic.NewTextBlock(m.Text))
			}
			for _, url := range m.Images {
				mediaType, data := splitDataURL(url)
				blocks = append(blocks, anthropic.NewImageBlockBase64(mediaType, data))
			}
			add(anthropic.MessageParamRoleUser, blocks...)
		}
	}
	return out
}
