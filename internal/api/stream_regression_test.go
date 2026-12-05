package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"tusev3/internal/entities"
)

type summaryLog struct {
	strings.Builder
	deltas []string
}

func (l *summaryLog) Thinking(s string) { l.deltas = append(l.deltas, s) }
func TestSummaryStream(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, e := range []string{`{"type":"response.reasoning_summary_text.delta","delta":"one"}`, `{"type":"response.reasoning_summary_text.delta","delta":" two"}`, `{"type":"response.reasoning_summary_text.done","text":"one two"}`, `{"type":"response.output_item.done","item":{"type":"reasoning","summary":[{"text":"one two"},{"text":"three"}]}}`} {
			fmt.Fprintf(w, "data: %s\n\n", e)
		}
	}))
	defer s.Close()
	var h []entities.Message
	var log summaryLog
	_, _, err := Turn(context.Background(), &h, entities.ApiRequestParams{Provider: entities.Provider{Base: s.URL, Key: "test", Proto: entities.ProtoResponses}}, &log, nil)
	if err != nil || len(log.deltas) != 3 || strings.Join(log.deltas, "") != "one two\n\nthree" || h[0].Summary != strings.Join(log.deltas, "") {
		t.Fatal(err, log.deltas, h)
	}
}
func TestLatePath(t *testing.T) {
	var p callPreview
	raw := `{"content":"` + strings.Repeat(`\"界`, 4000) + `","path":"test.go"}`
	for i := range len(raw) {
		p.add(raw[i : i+1])
	}
	var v map[string]string
	if err := json.Unmarshal([]byte(p.args.String()), &v); err != nil || v["path"] != "test.go" || p.received != len(raw) || p.args.Len() > 4200 {
		t.Fatal(err, p.received, p.args.Len())
	}
}
