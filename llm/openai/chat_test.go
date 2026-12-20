package openai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
)

func TestChatAndStreaming(t *testing.T) {
	first := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in chatRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || len(in.Messages) != 4 ||
			in.Messages[2].Role != "assistant" || in.Messages[3].Content != "What next?" ||
			in.Temperature == nil || *in.Temperature != 0 || in.MaxTokens != 20 {
			t.Errorf("chat request: %+v %v", in, err)
		}
		if !in.Stream {
			_, _ = io.WriteString(w, `{"model":"deployed","choices":[{"finish_reason":"stop","message":{"content":"Hello world"}}],"usage":{"prompt_tokens":10,"completion_tokens":2,"total_tokens":12}}`)
			return
		}
		if in.Options == nil || !in.Options.IncludeUsage {
			t.Error("missing usage option")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
		}
		select {
		case <-first:
		case <-r.Context().Done():
			return
		case <-time.After(5 * time.Second):
			t.Error("first chunk was buffered")
			return
		}
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\" world\"},\"finish_reason\":\"stop\"}]}\n\n"+
			"data: {\"model\":\"deployed\",\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":2,\"total_tokens\":12}}\n\n"+
			"data: [DONE]\n\n")
	}))
	defer server.Close()
	cfg := DefaultConfig()
	cfg.Endpoint, cfg.Model = server.URL, "deployment"
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	zero := 0.0
	request := llm.ChatRequest{Messages: []llm.Message{
		{Role: llm.RoleSystem, Text: "Be brief."}, {Role: llm.RoleUser, Text: "Hello"},
		{Role: llm.RoleAssistant, Text: "Hi!"}, {Role: llm.RoleUser, Text: "What next?"},
	}, MaxTokens: 20, Temperature: &zero}
	got, err := client.Chat(t.Context(), request)
	if err != nil || got.Text != "Hello world" || got.Usage == nil || got.Usage.TotalTokens != 12 || got.Model != "deployed" {
		t.Fatalf("chat: %+v, %v", got, err)
	}
	var text strings.Builder
	summary, err := client.Stream(t.Context(), request, func(delta string) error {
		if text.Len() == 0 {
			close(first)
		}
		text.WriteString(delta)
		return nil
	})
	if err != nil || text.String() != got.Text || summary.Model != got.Model || summary.FinishReason != "stop" ||
		summary.Usage == nil || *summary.Usage != *got.Usage {
		t.Fatalf("stream: text=%q summary=%+v err=%v", text.String(), summary, err)
	}
	llmtest.CheckChat(t, client, request, "Hello world")
}

func TestThrottleRetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "3")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	cfg := DefaultConfig()
	cfg.Endpoint, cfg.Model = srv.URL, "deployment"
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hello"}}}
	_, err = client.Chat(t.Context(), req)
	var throttle *llm.ThrottleError
	var status *StatusError
	if !errors.Is(err, llm.ErrThrottled) || !errors.As(err, &throttle) || throttle.RetryAfter != 3*time.Second ||
		!errors.As(err, &status) || status.Code != 429 {
		t.Fatal(err)
	}
	if delay := retryDelay(http.Header{"Retry-After-Ms": {"250"}}, time.Now()); delay != 250*time.Millisecond {
		t.Fatal(delay)
	}
}

func TestStreamAbortAndTruncation(t *testing.T) {
	event := "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\n"
	stop := context.Canceled
	if _, err := readStream(strings.NewReader(event), "test", func(string) error { return stop }); err != stop {
		t.Fatal(err)
	}
	if _, err := readStream(strings.NewReader(event), "test", func(string) error { return nil }); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

func FuzzChatStream(f *testing.F) {
	f.Add("data: {\"choices\":[{\"finish_reason\":\"stop\",\"delta\":{\"content\":\"hi\"}}]}\n\ndata: [DONE]\n\n")
	f.Add("data: {")
	f.Fuzz(func(_ *testing.T, input string) {
		_, _ = readStream(strings.NewReader(input), "test", func(string) error { return nil })
	})
}
