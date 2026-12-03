package openai_test

import (
	"os"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/openai"
)

func TestOllamaChat(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_TEST_OLLAMA_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires a real Ollama server")
	}
	cfg := openai.DefaultConfig()
	cfg.Endpoint, cfg.Model = endpoint, os.Getenv("GO_ENGINE_TEST_OLLAMA_MODEL")
	client, err := openai.New(cfg, openai.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	zero := 0.0
	in := llm.ChatRequest{Messages: []llm.Message{
		{Role: llm.RoleUser, Text: "My reference code is atlas."},
		{Role: llm.RoleAssistant, Text: "I will remember your reference code."},
		{Role: llm.RoleUser, Text: "What is my reference code?"},
	}, Temperature: &zero, MaxTokens: 64}
	reply, err := client.Chat(t.Context(), in)
	if err != nil || strings.TrimSpace(reply.Text) == "" || reply.Usage == nil || reply.Usage.TotalTokens <= 0 {
		t.Fatalf("chat = %+v, err = %v", reply, err)
	}
	var text strings.Builder
	meta, err := client.Stream(t.Context(), in, func(part string) error {
		_, _ = text.WriteString(part)
		return nil
	})
	if err != nil || strings.TrimSpace(text.String()) == "" || meta.Usage == nil || meta.Usage.TotalTokens <= 0 {
		t.Fatalf("stream = %q, metadata = %+v, err = %v", text.String(), meta, err)
	}
}
