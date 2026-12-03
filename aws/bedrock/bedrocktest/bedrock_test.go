package bedrocktest

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
)

func TestEmbeddingsAndReply(t *testing.T) {
	embeddings := Embeddings{"invoice": {1, 0}}
	vector, err := embeddings.Embed(t.Context(), "invoice")
	if err != nil || len(vector) != 2 {
		t.Fatal(vector, err)
	}
	vector[0] = 2
	if embeddings["invoice"][0] != 1 {
		t.Fatal("result mutated the configured vector")
	}
	if _, err := embeddings.Embed(t.Context(), "missing"); !errors.Is(err, core.ErrNotFound) {
		t.Fatal(err)
	}
	reply := Reply("billing")
	got, err := reply(t.Context(), bedrock.Request[string]{Validate: func(string) error { return nil }})
	if err != nil || got != "billing" {
		t.Fatal(got, err)
	}
}
