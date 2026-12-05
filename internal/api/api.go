package api

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"

	"tusev3/internal/entities"
)

// Turn sends history to the model, streams its text to w and appends the
// assistant message to history. It reports whether the model called tools.
func Turn(ctx context.Context, history *[]entities.Message, p entities.ApiRequestParams, w io.Writer, preview func(entities.ToolCall, int, bool)) (bool, entities.Usage, error) {
	if p.Provider.Proto != entities.ProtoResponses {
		return false, entities.Usage{}, fmt.Errorf("proto %q not supported", p.Provider.Proto)
	}
	client := openai.NewClient(option.WithBaseURL(p.Provider.Base), option.WithAPIKey(p.Provider.Key))

	params := responses.ResponseNewParams{
		Model:        p.Model,
		Instructions: openai.String(p.System),
		Reasoning:    shared.ReasoningParam{Effort: shared.ReasoningEffort(p.Effort), Summary: "auto"},
		Store:        openai.Bool(false),
	}
	for _, m := range *history {
		params.Input.OfInputItemList = append(params.Input.OfInputItemList, toInput(m)...)
	}
	for _, t := range p.Tools {
		params.Tools = append(params.Tools, responses.ToolUnionParam{OfFunction: &responses.FunctionToolParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  t.Parameters,
			Strict:      openai.Bool(true),
		}})
	}

	stream := client.Responses.NewStreaming(ctx, params)
	defer stream.Close()

	msg := entities.Message{Role: entities.RoleAssistant}
	var text strings.Builder
	var usage entities.Usage
	pending := map[int64]*callPreview{}
	var summary strings.Builder
	summarySeen := map[[2]int64]bool{}
	emitSummary := func(item, part int64, value string, delta bool) {
		key := [2]int64{item, part}
		if value == "" || (!delta && summarySeen[key]) {
			return
		}
		if !summarySeen[key] && summary.Len() > 0 {
			value = "\n\n" + value
		}
		summarySeen[key] = true
		summary.WriteString(value)
		if out, ok := w.(interface{ Thinking(string) }); ok {
			out.Thinking(value)
		}
	}
	seen := map[[2]int64]bool{}
	emit := func(item, part int64, value string, delta bool) {
		key := [2]int64{item, part}
		if value != "" && (delta || !seen[key]) {
			seen[key] = true
			text.WriteString(value)
			io.WriteString(w, value)
		}
	}
	for stream.Next() {
		ev := stream.Current()
		switch ev.Type {
		case "response.output_text.delta":
			emit(ev.OutputIndex, ev.ContentIndex, ev.Delta, true)
		case "response.output_text.done":
			emit(ev.OutputIndex, ev.ContentIndex, ev.Text, false)
		case "response.completed", "response.incomplete":
			u := ev.Response.Usage
			usage = entities.Usage{
				In: u.InputTokens, Out: u.OutputTokens, Cached: u.InputTokensDetails.CachedTokens,
				CacheUnknown: !u.InputTokensDetails.JSON.CachedTokens.Valid(),
			}
		case "response.output_item.added":
			if ev.Item.Type == "function_call" {
				fc := ev.Item.AsFunctionCall()
				c := entities.ToolCall{ID: fc.CallID, Name: fc.Name}
				p := &callPreview{call: c}
				pending[ev.OutputIndex] = p
				preview(p.add(fc.Arguments), p.received, false)
			}
		case "response.function_call_arguments.delta":
			if p := pending[ev.OutputIndex]; p != nil {
				c := p.add(ev.Delta)
				preview(c, p.received, false)
			}
		case "response.function_call_arguments.done":
			if p := pending[ev.OutputIndex]; p != nil && ev.Arguments != "" {
				c := p.call
				c.Args = ev.Arguments
				preview(c, len(c.Args), false)
			}
		case "response.reasoning_summary_text.delta":
			emitSummary(ev.OutputIndex, ev.SummaryIndex, ev.Delta, true)
		case "response.reasoning_summary_text.done":
			emitSummary(ev.OutputIndex, ev.SummaryIndex, ev.Text, false)
		case "response.reasoning_summary_part.done":
			emitSummary(ev.OutputIndex, ev.SummaryIndex, ev.Part.Text, false)
		case "response.output_item.done":
			switch ev.Item.Type {
			case "message":
				for i, part := range ev.Item.AsMessage().Content {
					if part.Type == "output_text" {
						emit(ev.OutputIndex, int64(i), part.Text, false)
					}
				}
			case "reasoning":
				for i, part := range ev.Item.AsReasoning().Summary {
					emitSummary(ev.OutputIndex, int64(i), part.Text, false)
				}
			case "function_call":
				fc := ev.Item.AsFunctionCall()
				c := entities.ToolCall{ID: fc.CallID, Name: fc.Name, Args: fc.Arguments}
				delete(pending, ev.OutputIndex)
				preview(c, len(c.Args), true)
				msg.Calls = append(msg.Calls, c)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return false, usage, err
	}
	msg.Summary = summary.String()
	msg.Text = text.String()
	*history = append(*history, msg)
	return len(msg.Calls) > 0, usage, nil
}

func toInput(m entities.Message) []responses.ResponseInputItemUnionParam {
	switch m.Role {
	case entities.RoleTool:
		output := responses.ResponseInputItemFunctionCallOutputOutputUnionParam{OfString: openai.String(m.Text)}
		if m.ImageURL != "" {
			output = responses.ResponseInputItemFunctionCallOutputOutputUnionParam{OfResponseFunctionCallOutputItemArray: responses.ResponseFunctionCallOutputItemListParam{{OfInputImage: &responses.ResponseInputImageContentParam{ImageURL: openai.String(m.ImageURL)}}}}
		}
		return []responses.ResponseInputItemUnionParam{{
			OfFunctionCallOutput: &responses.ResponseInputItemFunctionCallOutputParam{
				CallID: openai.String(m.CallID),
				Output: output,
			},
		}}
	default:
		var items []responses.ResponseInputItemUnionParam
		if m.Text != "" {
			items = append(items, responses.ResponseInputItemParamOfMessage(m.Text, responses.EasyInputMessageRole(m.Role)))
		}
		for _, c := range m.Calls {
			items = append(items, responses.ResponseInputItemParamOfFunctionCall(c.Args, c.ID, c.Name))
		}
		return items
	}
}
