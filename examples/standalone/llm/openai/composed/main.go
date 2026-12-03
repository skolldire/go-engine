package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/openai"
	"log"
	"os"
)

type Reply struct {
	Category string `json:"category"`
}

func main() {
	endpoint, model := os.Getenv("GO_ENGINE_LLM_ENDPOINT"), os.Getenv("GO_ENGINE_LLM_MODEL")
	if endpoint == "" || model == "" {
		fmt.Println("Set GO_ENGINE_LLM_ENDPOINT and GO_ENGINE_LLM_MODEL to run this example.")
		return
	}
	cfg := openai.DefaultConfig()
	cfg.Endpoint, cfg.Model = endpoint, model
	cfg.APIKeyHeader = os.Getenv("GO_ENGINE_LLM_AZURE_API_KEY") == "1"
	cfg.JSONMode = os.Getenv("GO_ENGINE_LLM_JSON_MODE") == "1"
	var deps openai.Dependencies
	if token := os.Getenv("GO_ENGINE_LLM_TOKEN"); token != "" {
		deps.Credentials = func(context.Context) (string, error) { return token, nil }
	}
	provider, err := openai.New(cfg, deps)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := llm.ConverseJSON(ctx, provider, llm.Request[Reply]{
		Input: llm.Input{
			Prompt: "Classify a duplicate charge.",
			Schema: []byte(`{"type":"object","properties":{"category":{"type":"string","enum":["billing"]}},"required":["category"],"additionalProperties":false}`),
		},
		Validate: func(reply Reply) error {
			if reply.Category != "billing" {
				return errors.New("unexpected category")
			}
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Category)
}
