package function_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/function"
	"github.com/skolldire/go-engine/aws/function/functiontest"
)

func handle(err error) {
	if err != nil {
		panic(err)
	}
}

func Example() {
	ctx := context.Background()
	port := functiontest.New(map[string]functiontest.Handler{"echo": func(_ context.Context, body []byte) ([]byte, error) { return body, nil }})
	got, err := function.Invoke[int, int](ctx, port, "echo", 42)
	handle(err)
	fmt.Println(got)
	// Output: 42
}

func FuzzConfig(f *testing.F) {
	f.Add("orders")
	f.Add("")
	f.Fuzz(func(t *testing.T, value string) {
		cfg := function.DefaultConfig()
		cfg.MaxPayloadBytes = len(value)
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
