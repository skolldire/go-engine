package bedrock_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	native "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
	"github.com/skolldire/go-engine/llm/routing"
)

func configured(t *testing.T, url, id string) *native.Client {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture")
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: url})
	if err != nil {
		t.Fatal(err)
	}
	c, err := native.New(session, native.Config{ModelID: id, MaxTokens: 64})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func fact(id string, op bedrock.Operation, protocol string, now time.Time) bedrock.Evidence {
	yes := true
	return bedrock.Evidence{ModelID: id, Operation: op, Protocol: protocol, Region: "us-east-1", Source: "fixture", Version: "1", Observed: now, Expires: now.Add(time.Hour), Supported: &yes, MaxTokens: 64, Features: []string{"temperature", "system", "history", "tools", "image/png", "application/pdf", "native-json"}}
}

func TestClosedAdmission(t *testing.T) {
	var sends atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { sends.Add(1); w.WriteHeader(403) }))
	defer server.Close()
	now := time.Unix(10, 0)
	clock := func() time.Time { return now }
	client := configured(t, server.URL, "profile-a")
	f := fact("profile-a", bedrock.Chat, "Converse", now)
	req := bedrock.Requirements{bedrock.Chat: {"system"}}
	no := f
	denied := false
	no.Supported = &denied
	for _, tc := range []struct {
		facts []bedrock.Evidence
		want  error
	}{
		{nil, bedrock.ErrUnknownCapability}, {[]bedrock.Evidence{no}, llm.ErrUnsupported}, {[]bedrock.Evidence{f, no}, bedrock.ErrUnknownCapability},
		{[]bedrock.Evidence{fact("profile-a", bedrock.Chat, "InvokeModelWithResponseStream", now)}, bedrock.ErrUnknownCapability},
		{[]bedrock.Evidence{fact("other", bedrock.Chat, "Converse", now)}, bedrock.ErrUnknownCapability},
	} {
		if _, err := bedrock.NewValidated(client, req, tc.facts, clock); !errors.Is(err, tc.want) {
			t.Fatal(err)
		}
	}
	f.Features = []string{"system"}
	c, err := bedrock.NewValidated(client, req, []bedrock.Evidence{f}, clock)
	if err != nil {
		t.Fatal(err)
	}
	f.Features[0] = "temperature"
	zero := 0.0
	msg := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "private"}}, Temperature: &zero}
	if _, err = c.Chat(t.Context(), msg); !errors.Is(err, llm.ErrUnsupported) {
		t.Fatal(err)
	}
	msg.Temperature = nil
	msg.MaxTokens = 65
	if _, err = c.Chat(t.Context(), msg); !errors.Is(err, llm.ErrUnsupported) {
		t.Fatal(err)
	}
	msg.MaxTokens = 0
	if _, err = c.Stream(t.Context(), msg, func(string) error { return nil }); !errors.Is(err, llm.ErrUnsupported) {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	if _, err = c.Chat(t.Context(), msg); !errors.Is(err, bedrock.ErrUnknownCapability) || sends.Load() != 0 {
		t.Fatal(err, sends.Load())
	}
}

func TestPortableOperations(t *testing.T) {
	now := time.Unix(10, 0)
	ops := bedrock.Requirements{bedrock.Chat: {"system"}, bedrock.Stream: {}, bedrock.Turn: {"tools", "image/png", "application/pdf"}, bedrock.StreamTurn: {"tools"}}
	var catalog []bedrock.Evidence
	for _, id := range []string{"A", "new-profile-B"} {
		for op := range ops {
			protocol := "Converse"
			if op == bedrock.Stream || op == bedrock.StreamTurn {
				protocol = "ConverseStream"
			}
			catalog = append(catalog, fact(id, op, protocol, now))
		}
	}
	for _, id := range []string{"A", "new-profile-B"} {
		t.Run(id, func(t *testing.T) {
			var sends atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sends.Add(1)
				var input struct {
					InferenceConfig struct {
						MaxTokens   int
						Temperature *float32
					}
					ToolConfig json.RawMessage
					Messages   json.RawMessage
				}
				if json.NewDecoder(r.Body).Decode(&input) != nil || !strings.HasPrefix(r.URL.Path, "/model/"+id+"/converse") || input.InferenceConfig.MaxTokens != 64 {
					t.Error("wrong route or default")
				}
				if input.ToolConfig != nil {
					if !strings.Contains(string(input.Messages), "image") || !strings.Contains(string(input.Messages), "document") || input.InferenceConfig.Temperature != nil {
						t.Error("turn changed")
					}
				} else if input.InferenceConfig.Temperature == nil || *input.InferenceConfig.Temperature != 0 {
					t.Error("zero lost")
				}
				if strings.HasSuffix(r.URL.Path, "-stream") {
					w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
					writeEvent(t, w, "messageStart", `{"role":"assistant"}`)
					writeEvent(t, w, "contentBlockDelta", `{"contentBlockIndex":0,"delta":{"text":"ok"}}`)
					writeEvent(t, w, "contentBlockStop", `{"contentBlockIndex":0}`)
					writeEvent(t, w, "messageStop", `{"stopReason":"end_turn"}`)
					return
				}
				_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"text":"ok"}]}},"stopReason":"end_turn"}`)
			}))
			defer server.Close()
			c, err := bedrock.NewValidated(configured(t, server.URL, id), ops, catalog, func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			zero := 0.0
			chat := llm.ChatRequest{Temperature: &zero, Messages: []llm.Message{{Role: llm.RoleSystem, Text: "brief"}, {Role: llm.RoleUser, Text: "hi"}}}
			ctx := t.Context()
			if v, err := c.Chat(ctx, chat); err != nil || v.Text != "ok" {
				t.Fatal(err)
			}
			var text string
			if _, err = c.Stream(ctx, chat, func(s string) error { text += s; return nil }); err != nil || text != "ok" {
				t.Fatal(err)
			}
			turn := llm.TurnRequest{Turns: []llm.Turn{{Role: llm.RoleUser, Parts: []llm.Part{{Text: "hi"}, {MIME: "application/pdf", Data: []byte("%PDF-1.7")}, {MIME: "image/png", Data: []byte("\x89PNG\r\n\x1a\n")}}}}, Tools: []llm.Tool{{Name: "lookup", Schema: []byte(`{"type":"object"}`)}}}
			if _, err = c.CompleteTurn(ctx, turn); err != nil {
				t.Fatal(err)
			}
			if _, err = c.StreamTurn(ctx, turn, func(llm.Fragment) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if sends.Load() != 4 {
				t.Fatal(sends.Load())
			}
		})
	}
}

func TestThrottleFallback(t *testing.T) {
	for _, tc := range []struct {
		header  string
		blocked bool
		wantB   int32
	}{{"3", false, 0}, {"", false, 0}, {"invalid", false, 0}, {"0", true, 0}, {"0", false, 1}} {
		var a, b atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "/A/") {
				a.Add(1)
			} else {
				b.Add(1)
			}
			if tc.header != "" {
				w.Header().Set("Retry-After", tc.header)
			}
			w.Header().Set("X-Amzn-Errortype", "ThrottlingException")
			w.WriteHeader(429)
			_, _ = io.WriteString(w, `{"message":"slow down"}`)
		}))
		defer srv.Close()
		var dest []routing.Destination
		for _, id := range []string{"A", "B"} {
			c, err := bedrock.New(configured(t, srv.URL, id))
			if err != nil {
				t.Fatal(err)
			}
			dest = append(dest, routing.Destination{ID: id, Client: c})
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		_, err := routing.Stream(ctx, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hello"}}}, dest, 2, func(_ context.Context, _ string, previous error) error {
			if previous != nil && tc.blocked {
				return errors.New("unconfirmed effect")
			}
			return nil
		}, func(string) error { return nil })
		cancel()
		if err == nil || a.Load() != 1 || b.Load() != tc.wantB {
			t.Fatal(tc, err, a.Load(), b.Load())
		}
	}
}
