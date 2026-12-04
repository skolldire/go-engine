package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
	"github.com/skolldire/go-engine/llm/otel"
	"go.opentelemetry.io/otel/trace/noop"
)

func main() {
	d, err := llmotel.New(llmotel.Config{Provider: "aws.bedrock", Model: "fixture"}, noop.NewTracerProvider().Tracer("example"), nil)
	if err != nil {
		panic(err)
	}
	fake := llmtest.New(llmtest.Replies{Turn: llm.TurnResult{Text: "ready"}})
	out, err := d.Turns(fake).CompleteTurn(context.Background(), llm.TurnRequest{})
	if err != nil {
		panic(err)
	}
	fmt.Println(out.Text)
}
