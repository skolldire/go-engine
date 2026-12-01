package queue

import (
	"context"
	"errors"
	"runtime/pprof"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

type fakeQueue struct{ sent []byte }

func (f *fakeQueue) Send(_ context.Context, body []byte, _ map[string]string) (string, error) {
	f.sent = body
	return "1", nil
}

func (f *fakeQueue) Consume(ctx context.Context, handler func(context.Context, Message[[]byte]) error, _ ConsumeOptions) error {
	return handler(ctx, Message[[]byte]{ID: "1", Body: f.sent})
}

func TestTypedJSON(t *testing.T) {
	type order struct{ ID int }
	q := &fakeQueue{}
	want := order{ID: 7}
	if _, err := SendJSON(t.Context(), q, want, nil); err != nil {
		t.Fatal(err)
	}
	if err := ConsumeJSON(t.Context(), q, func(_ context.Context, got Message[order]) error {
		if got.Body != want || got.ID != "1" {
			t.Fatalf("got %+v", got)
		}
		return nil
	}, DefaultConsumeOptions()); err != nil {
		t.Fatal(err)
	}
	q.sent = []byte("invalid")
	if err := ConsumeJSON(t.Context(), q, func(context.Context, Message[order]) error {
		t.Fatal("invalid JSON reached handler")
		return nil
	}, DefaultConsumeOptions()); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatal(err)
	}
}

func FuzzQueueName(f *testing.F) {
	f.Add("pedidos")
	f.Add("https://example.org/queue")
	f.Fuzz(func(t *testing.T, name string) {
		err := (Config{Name: name}).Validate()
		if err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}

func TestNoGoroutineLeaks(t *testing.T) {
	profile := pprof.Lookup("goroutineleak")
	if profile == nil || profile.Count() != 0 {
		t.Fatal("leaked goroutines")
	}
}
