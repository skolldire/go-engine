package bedrock

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestStreamRetryBoundary(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	session = session.WithMiddleware(func(_ string, call func(context.Context) error) func(context.Context) error {
		return func(ctx context.Context) error {
			if core.IsRetryableRead(ctx) {
				t.Error("inference classified as a read")
			}
			if err := call(ctx); err != nil {
				return call(ctx)
			}
			return nil
		}
	})
	c, err := New(session, Config{ModelID: "example"})
	if err != nil {
		t.Fatal(err)
	}
	for _, before := range []bool{true, false} {
		sends, callbacks := 0, 0
		stop := errors.New("stop")
		_, err = c.streamOnceVisible(t.Context(), func(string) error { callbacks++; return stop }, func(_ context.Context, emit func(string) error) (TextResult, error) {
			sends++
			if before && sends == 1 {
				return TextResult{}, errors.New("connection failed")
			}
			return TextResult{}, emit("first")
		})
		if !errors.Is(err, stop) || callbacks != 1 || sends != map[bool]int{true: 2, false: 1}[before] {
			t.Fatal(err, sends, callbacks)
		}
	}
}
