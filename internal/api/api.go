package api

import (
	"context"
	"fmt"
	"io"
	"strings"

	"tusev3/internal/entities"
)

type previewFunc func(entities.ToolCall, int, bool)

type turnFunc func(context.Context, []entities.Message, entities.ApiRequestParams, io.Writer, previewFunc) (entities.Message, entities.Usage, error)

var protos = map[entities.Proto]turnFunc{
	entities.ProtoResponses: responsesTurn,
	entities.ProtoChat:      chatTurn,
	entities.ProtoMessages:  messagesTurn,
}

// Turn sends history to the model, streams its text to w and appends the
// assistant message to history, even a partial one when the stream fails.
// It reports whether the model called tools.
func Turn(ctx context.Context, history *[]entities.Message, p entities.ApiRequestParams, w io.Writer, preview previewFunc) (bool, entities.Usage, error) {
	turn, ok := protos[p.Provider.Proto]
	if !ok {
		return false, entities.Usage{}, fmt.Errorf("proto %q not supported", p.Provider.Proto)
	}
	if preview == nil {
		preview = func(entities.ToolCall, int, bool) {}
	}
	msg, usage, err := turn(ctx, *history, p, w, preview)
	if err != nil {
		msg.Calls, msg.Signature = nil, ""
	}
	if err == nil || msg.Text != "" || msg.Summary != "" {
		*history = append(*history, msg)
	}
	return err == nil && len(msg.Calls) > 0, usage, err
}

func thinking(w io.Writer, s string) {
	if t, ok := w.(interface{ Thinking(string) }); ok && s != "" {
		t.Thinking(s)
	}
}

func splitDataURL(url string) (mediaType, data string) {
	meta, data, _ := strings.Cut(strings.TrimPrefix(url, "data:"), ",")
	return strings.TrimSuffix(meta, ";base64"), data
}
