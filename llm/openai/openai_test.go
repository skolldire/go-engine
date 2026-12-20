package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
)

func TestChatCompletions(t *testing.T) {
	for _, tc := range []struct {
		name, path, bearer, key string
		local, jsonMode         bool
	}{
		{name: "OpenAI", path: "/v1/chat/completions", bearer: "Bearer sample"},
		{name: "Azure", path: "/openai/v1/chat/completions?api-version=v1", key: "sample"},
		{name: "Ollama", path: "/v1/chat/completions", local: true, jsonMode: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.RequestURI() != tc.path ||
					r.Header.Get("Authorization") != tc.bearer ||
					r.Header.Get("Api-Key") != tc.key {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
				}
				var request request
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if request.Model != "support" || len(request.Messages) != 2 || request.Messages[1] != (message{"user", "I was charged twice."}) ||
					request.Messages[0].Role != "system" || !strings.HasPrefix(request.Messages[0].Content, "Classify support tickets.") {
					t.Errorf("unexpected payload: %+v", request)
				}
				if tc.jsonMode {
					if request.Format.Type != "json_object" || request.Format.Schema != nil ||
						!strings.Contains(request.Messages[0].Content, `"type":"object"`) {
						t.Errorf("unexpected JSON mode: %+v", request)
					}
				} else if request.Format.Type != "json_schema" || request.Format.Schema == nil ||
					!strings.Contains(string(request.Format.Schema.Schema), `"type":"object"`) {
					t.Errorf("missing JSON schema: %+v", request.Format)
				}
				_, _ = fmt.Fprint(w, `{"choices":[{"finish_reason":"stop","message":{"content":"{\"category\":\"billing\"}"}}]}`)
			})
			cfg := DefaultConfig()
			cfg.Model, cfg.APIKeyHeader, cfg.JSONMode = "support", tc.key != "", tc.jsonMode
			var server *httptest.Server
			var deps Dependencies
			if tc.local {
				server = httptest.NewServer(handler)
			} else {
				server = httptest.NewTLSServer(handler)
				deps.Credentials = func(context.Context) (string, error) { return "sample", nil }
			}
			defer server.Close()
			cfg.Endpoint, deps.HTTPClient = server.URL+tc.path, server.Client()
			client, err := New(cfg, deps)
			if err != nil {
				t.Fatal(err)
			}
			type result struct{ Category string }
			req := llm.Request[result]{
				Input: llm.Input{System: "Classify support tickets.", Prompt: "I was charged twice.", Schema: []byte(`{"type":"object"}`)},
				Validate: func(got result) error {
					if got.Category != "billing" {
						return errors.New("invalid category")
					}
					return nil
				},
			}
			llmtest.CheckStructured(t, client, req, llm.GenerationOptions{})
			got, err := llm.ConverseJSON(t.Context(), client, req)
			if err != nil || got.Category != "billing" {
				t.Fatalf("result = %+v, err = %v", got, err)
			}
		})
	}
}

func TestEndpointDoesNotFollowRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat" {
			t.Errorf("redirect reached %s", r.URL.Path)
		}
		http.Redirect(w, r, "/redirect", http.StatusFound)
	}))
	defer server.Close()
	cfg := DefaultConfig()
	cfg.Endpoint, cfg.Model = server.URL+"/chat", "support"
	_, err := New(cfg, Dependencies{Credentials: func(context.Context) (string, error) { return "sample", nil }})
	if !errors.Is(err, llm.ErrInvalidInput) {
		t.Fatalf("accepted credentials over HTTP: %v", err)
	}
	client, err := New(cfg, Dependencies{HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Converse(t.Context(), llm.Input{Prompt: "Classify", Schema: []byte(`{"type":"object"}`)})
	var response *StatusError
	var transport *url.Error
	if !errors.As(err, &response) || response.Code != http.StatusFound || errors.As(err, &transport) {
		t.Fatalf("redirect response: %v", err)
	}
}

func TestReadResponseRejectsIncompleteOutput(t *testing.T) {
	for _, response := range []string{
		`{"choices":[]}`,
		`{"choices":[{"finish_reason":"length","message":{"content":"{}"}}]}`,
		`{"choices":[{"finish_reason":"stop","message":{"content":"{}","refusal":"refused"}}]}`,
		strings.Repeat(" ", responseLimit+1),
	} {
		if _, err := readResponse(strings.NewReader(response)); !errors.Is(err, llm.ErrInvalidResponse) {
			t.Fatalf("invalid response accepted: %v", err)
		}
	}
}

func FuzzResponse(f *testing.F) {
	f.Add(`{"choices":[{"finish_reason":"stop","message":{"content":"{}"}}]}`)
	f.Fuzz(func(_ *testing.T, body string) { _, _ = readResponse(strings.NewReader(body)) })
}
