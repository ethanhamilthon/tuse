package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"tusev3/internal/entities"
)

func TestStreamingToolPreview(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, event := range []string{
			`{"type":"response.output_item.added","output_index":0,"item":{"type":"function_call","call_id":"a","name":"bash"}}`,
			`{"type":"response.function_call_arguments.delta","output_index":0,"delta":"{\"command\":\"pw"}`,
			`{"type":"response.output_item.done","output_index":0,"item":{"type":"function_call","call_id":"a","name":"bash","arguments":"{\"command\":\"pwd\"}"}}`,
		} {
			fmt.Fprintf(w, "data: %s\n\n", event)
		}
	}))
	defer s.Close()
	var history []entities.Message
	var got []entities.ToolCall
	called, _, err := Turn(context.Background(), &history, entities.ApiRequestParams{Provider: entities.Provider{Base: s.URL, Key: "test", Proto: entities.ProtoResponses}}, io.Discard, func(c entities.ToolCall, _ int, final bool) {
		got = append(got, c)
		if final != (len(got) == 3) {
			t.Errorf("unexpected final flag %v", final)
		}
	})
	if err != nil || !called || len(got) != 3 || got[0].Name != "bash" || got[1].Args != `{"command":"pw` || got[2].Args != `{"command":"pwd"}` || history[0].Calls[0] != got[2] {
		t.Fatalf("called=%v err=%v previews=%v history=%v", called, err, got, history)
	}
}
