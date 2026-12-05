package api

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"

	"tusev3/internal/entities"
)

const reasoningSummary = "auto"

type partKey [2]int64

type dedup struct {
	stream *textStream
	seen   map[partKey]bool
	gap    string
}

func (d *dedup) add(item, part int64, value string, delta bool) {
	key := partKey{item, part}
	if value == "" || (!delta && d.seen[key]) {
		return
	}
	if !d.seen[key] && d.stream.Len() > 0 {
		value = d.gap + value
	}
	d.seen[key] = true
	d.stream.add(value)
}

func responsesTurn(ctx context.Context, p entities.Provider, req entities.Request, emit emitFunc) (entities.Message, entities.Usage, error) {
	params := responses.ResponseNewParams{
		Model:        req.Model,
		Instructions: openai.String(req.System),
		Reasoning:    shared.ReasoningParam{Effort: shared.ReasoningEffort(req.Effort), Summary: reasoningSummary},
		Store:        openai.Bool(false),
	}
	for _, m := range req.History {
		params.Input.OfInputItemList = append(params.Input.OfInputItemList, toInput(m)...)
	}
	for _, t := range req.Tools {
		params.Tools = append(params.Tools, responses.ToolUnionParam{OfFunction: &responses.FunctionToolParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  t.Parameters,
			Strict:      openai.Bool(true),
		}})
	}
	client := openaiClient(p)
	stream := client.Responses.NewStreaming(ctx, params)
	defer stream.Close()

	var msg entities.Message
	var usage entities.Usage
	callIDs := map[int64]string{}
	textOut, reasoningOut := streams(emit)
	text := dedup{stream: textOut, seen: map[partKey]bool{}}
	summary := dedup{stream: reasoningOut, seen: map[partKey]bool{}, gap: "\n\n"}
	for stream.Next() {
		ev := stream.Current()
		switch ev.Type {
		case "response.output_text.delta":
			text.add(ev.OutputIndex, ev.ContentIndex, ev.Delta, true)
		case "response.output_text.done":
			text.add(ev.OutputIndex, ev.ContentIndex, ev.Text, false)
		case "response.reasoning_summary_text.delta":
			summary.add(ev.OutputIndex, ev.SummaryIndex, ev.Delta, true)
		case "response.reasoning_summary_text.done":
			summary.add(ev.OutputIndex, ev.SummaryIndex, ev.Text, false)
		case "response.reasoning_summary_part.done":
			summary.add(ev.OutputIndex, ev.SummaryIndex, ev.Part.Text, false)
		case "response.completed", "response.incomplete":
			u := ev.Response.Usage
			usage = entities.Usage{
				In: u.InputTokens, Out: u.OutputTokens, Cached: u.InputTokensDetails.CachedTokens,
				CacheUnknown: !u.InputTokensDetails.JSON.CachedTokens.Valid(),
			}
		case "response.output_item.added":
			if ev.Item.Type == "function_call" {
				fc := ev.Item.AsFunctionCall()
				callIDs[ev.OutputIndex] = fc.CallID
				emit(entities.ToolStarted{ID: fc.CallID, Name: fc.Name})
			}
		case "response.function_call_arguments.delta":
			emit.args(callIDs[ev.OutputIndex], ev.Delta)
		case "response.output_item.done":
			switch ev.Item.Type {
			case "message":
				for i, part := range ev.Item.AsMessage().Content {
					if part.Type == "output_text" {
						text.add(ev.OutputIndex, int64(i), part.Text, false)
					}
				}
			case "reasoning":
				for i, part := range ev.Item.AsReasoning().Summary {
					summary.add(ev.OutputIndex, int64(i), part.Text, false)
				}
			case "function_call":
				fc := ev.Item.AsFunctionCall()
				msg.Calls = append(msg.Calls, entities.ToolCall{ID: fc.CallID, Name: fc.Name, Args: fc.Arguments})
			}
		}
	}
	msg.Text, msg.Thinking = textOut.String(), thinking(reasoningOut.String(), nil)
	return msg, usage, stream.Err()
}

func toInput(m entities.Message) []responses.ResponseInputItemUnionParam {
	switch {
	case m.Role == entities.RoleTool:
		output := responses.ResponseInputItemFunctionCallOutputOutputUnionParam{OfString: openai.String(m.Text)}
		return []responses.ResponseInputItemUnionParam{{
			OfFunctionCallOutput: &responses.ResponseInputItemFunctionCallOutputParam{CallID: openai.String(m.Result.CallID), Output: output},
		}}
	case len(m.Attachments) > 0:
		var content responses.ResponseInputMessageContentListParam
		if m.Text != "" {
			content = append(content, responses.ResponseInputContentParamOfInputText(m.Text))
		}
		for _, a := range m.Attachments {
			img := responses.ResponseInputContentParamOfInputImage(responses.ResponseInputImageDetailAuto)
			img.OfInputImage.ImageURL = openai.String(a.DataURL())
			content = append(content, img)
		}
		return []responses.ResponseInputItemUnionParam{responses.ResponseInputItemParamOfMessage(content, responses.EasyInputMessageRoleUser)}
	}
	var items []responses.ResponseInputItemUnionParam
	if m.Text != "" {
		items = append(items, responses.ResponseInputItemParamOfMessage(m.Text, responses.EasyInputMessageRole(m.Role)))
	}
	for _, c := range m.Calls {
		items = append(items, responses.ResponseInputItemParamOfFunctionCall(c.Args, c.ID, c.Name))
	}
	return items
}
