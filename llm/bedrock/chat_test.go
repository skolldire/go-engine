package bedrock_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/smithy-go/eventstream"
	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
	"github.com/skolldire/go-engine/llm/llmtest"
)

func TestChatAndStreaming(t *testing.T) {
	first := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Messages        []struct{ Role string }
			System          []struct{ Text string }
			InferenceConfig struct {
				MaxTokens   int32
				Temperature *float32
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) != 3 ||
			input.Messages[1].Role != "assistant" || len(input.System) != 1 || input.System[0].Text != "Be brief." ||
			input.InferenceConfig.MaxTokens != 40 || input.InferenceConfig.Temperature == nil || *input.InferenceConfig.Temperature != 0 {
			t.Errorf("request: %+v, %v", input, err)
		}
		w.Header().Set("Content-Type", "application/json")
		if !strings.HasSuffix(r.URL.Path, "/converse-stream") {
			_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"text":"Hello world"}]}},"stopReason":"end_turn","usage":{"inputTokens":10,"outputTokens":2,"totalTokens":12}}`)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		writeEvent(t, w, "messageStart", `{"role":"assistant"}`)
		writeEvent(t, w, "contentBlockDelta", `{"contentBlockIndex":0,"delta":{"text":"Hello"}}`)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
		}
		select {
		case <-first:
		case <-r.Context().Done():
			return
		case <-time.After(5 * time.Second):
			t.Error("first delta was buffered")
			return
		}
		writeEvent(t, w, "contentBlockDelta", `{"contentBlockIndex":0,"delta":{"text":" world"}}`)
		writeEvent(t, w, "contentBlockStop", `{"contentBlockIndex":0}`)
		writeEvent(t, w, "messageStop", `{"stopReason":"end_turn"}`)
		writeEvent(t, w, "metadata", `{"usage":{"inputTokens":10,"outputTokens":2,"totalTokens":12},"metrics":{"latencyMs":10}}`)
	}))
	defer server.Close()
	client := bedrockFixtureClient(t, server.URL)
	zero := 0.0
	request := llm.ChatRequest{Messages: []llm.Message{
		{Role: llm.RoleSystem, Text: "Be brief."}, {Role: llm.RoleUser, Text: "Hello"},
		{Role: llm.RoleAssistant, Text: "Hi!"}, {Role: llm.RoleUser, Text: "What next?"},
	}, MaxTokens: 40, Temperature: &zero}
	reply, err := client.Chat(t.Context(), request)
	if err != nil || reply.Text != "Hello world" || reply.Usage == nil || reply.Usage.TotalTokens != 12 || reply.FinishReason != "stop" {
		t.Fatalf("reply = %+v, err = %v", reply, err)
	}
	var text strings.Builder
	got, err := client.Stream(t.Context(), request, func(delta string) error {
		if text.Len() == 0 {
			close(first)
		}
		text.WriteString(delta)
		return nil
	})
	if err != nil || text.String() != reply.Text || got.Usage == nil || *got.Usage != *reply.Usage ||
		got.FinishReason != "stop" || got.Model != reply.Model {
		t.Fatalf("stream = %q %+v, err = %v, cause = %v", text.String(), got, err, errors.Unwrap(err))
	}
	llmtest.CheckChat(t, client, request, "Hello world")
}

func writeEvent(t *testing.T, dst io.Writer, kind, payload string) {
	t.Helper()
	var headers eventstream.Headers
	headers.Set(":message-type", eventstream.StringValue("event"))
	headers.Set(":event-type", eventstream.StringValue(kind))
	headers.Set(":content-type", eventstream.StringValue("application/json"))
	if err := eventstream.NewEncoder().Encode(dst, eventstream.Message{Headers: headers, Payload: []byte(payload)}); err != nil {
		t.Error(err)
	}
}

func bedrockFixtureClient(t *testing.T, endpoint string) *bedrock.Client {
	return fixtureStrategy(t, endpoint, bedrock.New)
}
func fixtureStrategy(t *testing.T, endpoint string, build func(*awsbedrock.Client) (*bedrock.Client, error)) *bedrock.Client {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "amazon.nova-lite-v1:0"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := build(native)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Amzn-Errortype", "ThrottlingException")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"message":"slow down"}`)
	}))
	defer srv.Close()
	client := bedrockFixtureClient(t, srv.URL)
	llmtest.CheckStructuredFailure(t, client, llm.ErrThrottled)
	_, err := client.Chat(t.Context(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hello"}}})
	if !errors.Is(err, llm.ErrThrottled) || !errors.Is(err, core.ErrThrottled) {
		t.Fatal(err)
	}
}

func TestPhysicalAttempts(t *testing.T) {
	for _, status := range []int{429, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var sends atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sends.Add(1)
				w.Header().Set("X-Amzn-Errortype", map[int]string{429: "ThrottlingException", 503: "ServiceUnavailableException"}[status])
				w.Header().Set("Retry-After", "3")
				w.WriteHeader(status)
				_, _ = io.WriteString(w, `{"message":"unavailable"}`)
			}))
			defer server.Close()
			client := bedrockFixtureClient(t, server.URL)
			chat := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hello"}}}
			turn := llm.TurnRequest{Turns: []llm.Turn{{Role: llm.RoleUser, Parts: []llm.Part{{Text: "hello"}}}}}
			check := func(err error) {
				t.Helper()
				var throttle *llm.ThrottleError
				if status == 429 && (!errors.As(err, &throttle) || throttle.RetryAfter != 3*time.Second || !errors.Is(err, core.ErrThrottled) || !errors.Is(err, llm.ErrThrottled)) {
					t.Errorf("wrong throttle: %#v", throttle)
				}
				if n := sends.Swap(0); n != 1 || err == nil {
					t.Fatalf("got %d sends, error %v", n, err)
				}
			}
			_, err := client.Chat(t.Context(), chat)
			check(err)
			_, err = client.Stream(t.Context(), chat, func(string) error { t.Error("unexpected text"); return nil })
			check(err)
			_, err = client.CompleteTurn(t.Context(), turn)
			check(err)
			_, err = client.StreamTurn(t.Context(), turn, func(llm.Fragment) error { t.Error("unexpected fragment"); return nil })
			check(err)
			_, _, err = client.ConverseStructured(t.Context(), llm.Input{Prompt: "hello", Schema: []byte(`{"type":"object"}`)}, llm.GenerationOptions{})
			check(err)
		})
	}
}
