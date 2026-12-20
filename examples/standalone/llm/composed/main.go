package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/skolldire/go-engine/llm"
)

type Reply struct {
	Category string `json:"category"`
}

func main() {
	ctx := context.Background()
	provider := llm.ProviderFunc(func(context.Context, llm.Input) (json.RawMessage, error) {
		return json.RawMessage(`{"category":"billing"}`), nil
	})
	logged := llm.ProviderFunc(func(ctx context.Context, in llm.Input) (json.RawMessage, error) {
		log.Print("requesting structured model output")
		return provider.Converse(ctx, in)
	})
	result, err := llm.ConverseJSON(ctx, logged, llm.Request[Reply]{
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
