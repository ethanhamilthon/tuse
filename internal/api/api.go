package api

import (
	"context"
	"iter"
	"strings"

	"tusev3/internal/entities"
)

type Client interface {
	Stream(ctx context.Context, req entities.Request) iter.Seq2[entities.Event, error]
	Models(ctx context.Context) ([]string, error)
}

type emitFunc func(entities.Event)

func (emit emitFunc) args(id, delta string) {
	if id != "" && delta != "" {
		emit(entities.ToolArgsDelta{ID: id, Bytes: len(delta)})
	}
}

type protocol struct {
	turn   func(context.Context, entities.Provider, entities.Request, emitFunc) (entities.Message, entities.Usage, error)
	models func(context.Context, entities.Provider) ([]string, error)
}

var protocols = map[entities.Proto]protocol{
	entities.ProtoResponses: {responsesTurn, openaiModels},
	entities.ProtoChat:      {chatTurn, openaiModels},
	entities.ProtoMessages:  {messagesTurn, anthropicModels},
}

type client struct {
	provider entities.Provider
	protocol
}

func New(p entities.Provider) Client { return retrying{client{p, protocols[p.Proto]}} }

func (c client) Models(ctx context.Context) ([]string, error) { return c.models(ctx, c.provider) }

func (c client) Stream(ctx context.Context, req entities.Request) iter.Seq2[entities.Event, error] {
	return func(yield func(entities.Event, error) bool) {
		stopped := false
		emit := func(e entities.Event) {
			if !stopped {
				stopped = !yield(e, nil)
			}
		}
		msg, usage, err := c.turn(ctx, c.provider, req, emit)
		if stopped {
			return
		}
		msg.Role = entities.RoleAssistant
		if err != nil {
			msg.Calls = nil
			if msg.Thinking != nil {
				msg.Thinking.Opaque = nil
			}
		}
		if !yield(entities.TurnDone{Message: msg, Usage: usage}, nil) || err == nil {
			return
		}
		yield(nil, err)
	}
}

func thinking(text string, opaque []byte) *entities.Thinking {
	if text == "" && opaque == nil {
		return nil
	}
	return &entities.Thinking{Text: text, Opaque: opaque}
}

type textStream struct {
	strings.Builder
	emit emitFunc
	wrap func(string) entities.Event
}

func (t *textStream) add(s string) {
	if s != "" {
		t.WriteString(s)
		t.emit(t.wrap(s))
	}
}

func streams(emit emitFunc) (text, reasoning *textStream) {
	return &textStream{emit: emit, wrap: func(s string) entities.Event { return entities.TextDelta{Text: s} }},
		&textStream{emit: emit, wrap: func(s string) entities.Event { return entities.ThinkingDelta{Text: s} }}
}
