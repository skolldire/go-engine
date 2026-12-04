package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
)

func toolRequest() llm.TurnRequest {
	return llm.TurnRequest{Turns: []llm.Turn{{Role: llm.RoleUser, Parts: []llm.Part{{Text: "Look up the order"}}}},
		Tools: []llm.Tool{{Name: "lookup", Schema: json.RawMessage(`{"type":"object"}`), Validate: func(raw json.RawMessage) error {
			var args struct {
				ID int `json:"id"`
			}
			if json.Unmarshal(raw, &args) != nil || args.ID < 1 {
				return llm.ErrInvalidResponse
			}
			return nil
		}}},
	}
}

func TestStreamTurnFragments(t *testing.T) {
	first := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input turnPayload
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || !input.Stream || len(input.Tools) != 1 {
			t.Error(err, input)
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"looking\"}}]}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-first:
		case <-r.Context().Done():
			return
		}
		fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"lookup","arguments":"{\"id\":"}},{"index":1,"id":"call_2","type":"function","function":{"name":"lookup","arguments":"{\"id\":2}"}}]}}]}`+"\n\n")
		fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"1}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	cfg := DefaultConfig()
	cfg.Endpoint, cfg.Model, cfg.Timeout = srv.URL, "fixture", 3*time.Second
	c, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.StreamTurn(t.Context(), toolRequest(), func(fragment llm.Fragment) error {
		if fragment.Text == "looking" {
			close(first)
		}
		return nil
	})
	if err != nil || out.Text != "looking" || len(out.Calls) != 2 || string(out.Calls[0].Arguments) != `{"id":1}` || out.Usage != nil {
		t.Fatal(out, err)
	}
}

func TestTurnStreamFailure(t *testing.T) {
	body := `data: {"choices":[{"delta":{"content":"partial"}}]}` + "\n\n"
	consumerErr := errors.New("stop consumption")
	for _, tc := range []struct{ yieldErr, want error }{{nil, io.ErrUnexpectedEOF}, {consumerErr, consumerErr}} {
		_, err := readTurnStream(context.Background(), strings.NewReader(body), "fixture", toolRequest(), func(llm.Fragment) error { return tc.yieldErr })
		if !errors.Is(err, tc.want) {
			t.Fatal(err)
		}
	}
}

func TestStructuredMetadataAndClassifications(t *testing.T) {
	for _, tc := range []struct {
		finish, refusal string
		want            error
	}{{"stop", "", nil}, {"length", "", llm.ErrTruncated}, {"content_filter", "", llm.ErrFiltered}, {"stop", "decline", llm.ErrRefused}} {
		wire := fmt.Sprintf(`{"model":"fixture","usage":{"prompt_tokens":2,"completion_tokens":4,"total_tokens":6},"choices":[{"finish_reason":%q,"message":{"content":"{\"id\":42}","refusal":%q}}]}`, tc.finish, tc.refusal)
		_, summary, err := readStructured(strings.NewReader(wire), "default")
		if !errors.Is(err, tc.want) || summary.Model != "fixture" || summary.Usage == nil || summary.Usage.TotalTokens != 6 {
			t.Fatal(summary, err)
		}
	}
}
