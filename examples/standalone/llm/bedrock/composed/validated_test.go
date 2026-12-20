package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	native "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

func TestExternalConsumer(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/model/new-model/converse" {
			t.Error(r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"text":"hello"}]}},"stopReason":"end_turn"}`)
	}))
	defer srv.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := native.New(session, native.Config{ModelID: "new-model", MaxTokens: 32})
	if err != nil {
		t.Fatal(err)
	}
	yes := true
	now := time.Now()
	facts := []bedrock.Evidence{{ModelID: client.ModelID(), Region: "us-east-1", Operation: bedrock.Chat, Protocol: "Converse", Supported: &yes, Observed: now, Expires: now.Add(time.Hour), Source: "fixture", Version: "1", MaxTokens: 32}}
	required := bedrock.Requirements{bedrock.Chat: {}}
	if _, err = bedrock.NewValidated(client, required, nil, time.Now); !errors.Is(err, bedrock.ErrUnknownCapability) {
		t.Fatal(err)
	}
	legacy, err := bedrock.New(client)
	if err != nil {
		t.Fatal(err)
	}
	validated, err := bedrock.NewValidated(client, required, facts, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []llm.ChatProvider{legacy, validated} {
		result, err := p.Chat(t.Context(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hi"}}})
		if err != nil || result.Text != "hello" {
			t.Fatal(result, err)
		}
	}
}
