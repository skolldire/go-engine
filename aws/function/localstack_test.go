package function

import (
	"errors"
	"os"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestLocalStack(t *testing.T) {
	endpoint := os.Getenv("L17_LOCALSTACK_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires LocalStack Lambda")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, DefaultConfig(), Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Invoke[int, int](ctx, client, "go-engine-nonexistent-function", 42); !errors.Is(err, core.ErrNotFound) {
		t.Fatal(err)
	}
}
