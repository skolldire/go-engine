package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	azure "github.com/skolldire/go-engine/azure/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/openai"
)

var testIdentitySequence atomic.Uint64

func TestAzureOpenAIBearerRenewal(t *testing.T) {
	// Keep the Cognitive Services scope fixed and isolate the SDK cache by identity.
	clientID := fmt.Sprintf("00000000-0000-0000-0000-%012x", testIdentitySequence.Add(1))
	var issued atomic.Int32
	identity := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Identity-Header") != "fixture" || r.URL.Query().Get("client_id") != clientID ||
			r.URL.Query().Get("resource") != strings.TrimSuffix(azure.CognitiveServicesScope, "/.default") {
			t.Error("wrong managed identity audience or header")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		n := issued.Add(1)
		lifetime := time.Hour
		if n == 1 {
			// This token is valid for this call but inside the SDK's renewal window.
			lifetime = time.Minute
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": fmt.Sprintf("fixture-%d", n), "expires_in": int(lifetime.Seconds()),
			"expires_on": time.Now().Add(lifetime).Unix(), "token_type": "Bearer",
		})
	}))
	defer identity.Close()
	t.Setenv("IDENTITY_ENDPOINT", identity.URL)
	t.Setenv("IDENTITY_HEADER", "fixture")
	t.Setenv("AZURE_CLIENT_ID", "")

	var received atomic.Int32
	model := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := received.Add(1)
		expected := fmt.Sprintf("Bearer fixture-%d", min(n, 2))
		var body struct{ Model string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "support-deployment" ||
			r.URL.Path != "/openai/v1/chat/completions" || r.Header.Get("Authorization") != expected ||
			r.Header.Get("api-key") != "" {
			t.Error("unexpected Azure OpenAI deployment or authentication")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"finish_reason":"stop","message":{"content":"{\"category\":\"billing\"}"}}]}`)
	}))
	defer model.Close()

	cfg := azure.DefaultConfig()
	cfg.Mode, cfg.ClientID = azure.ManagedIdentity, clientID
	session, err := azure.New(cfg, azure.Dependencies{HTTPClient: identity.Client()})
	if err != nil {
		t.Fatal(err)
	}
	provider, err := openChat(session, model.URL+"/openai/v1/chat/completions", "support-deployment", openai.Dependencies{HTTPClient: model.Client()})
	if err != nil {
		t.Fatal(err)
	}
	type classification struct{ Category string }
	request := llm.Request[classification]{
		Input: llm.Input{Prompt: "Duplicate charge", Schema: []byte(`{"type":"object"}`)},
		Validate: func(result classification) error {
			if result.Category != "billing" {
				return fmt.Errorf("unexpected category %q", result.Category)
			}
			return nil
		},
	}
	for range 3 {
		if result, err := llm.ConverseJSON(t.Context(), provider, request); err != nil || result.Category != "billing" {
			t.Fatalf("classification = %+v, err = %v", result, err)
		}
	}
	if n := issued.Load(); n != 2 {
		t.Fatalf("token requests = %d, want one acquisition and one renewal", n)
	}
}
