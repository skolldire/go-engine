package engine

import (
	"context"
	"errors"
	"reflect"
	"runtime/pprof"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStackLIFOAndJoinedErrors(t *testing.T) {
	var stack Stack
	failure := errors.New("close failed")
	var closed []string
	for _, name := range []string{"database", "consumer", "http"} {
		if err := stack.Defer(name, func(context.Context) error {
			closed = append(closed, name)
			if name == "consumer" {
				return failure
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	first := stack.Close(t.Context())
	if !errors.Is(first, failure) || !strings.Contains(first.Error(), "consumer") ||
		!reflect.DeepEqual(closed, []string{"http", "consumer", "database"}) {
		t.Fatalf("close order %v: %v", closed, first)
	}
	if again := stack.Close(t.Context()); again != first || len(closed) != 3 {
		t.Fatalf("repeat close order %v: %v", closed, again)
	}
	if err := stack.Defer("extra", func(context.Context) error { return nil }); !errors.Is(err, ErrStackClosed) {
		t.Fatal(err)
	}
}

func TestStackConcurrentWaitAndPanic(t *testing.T) {
	var stack Stack
	started := make(chan struct{})
	release := make(chan struct{})
	var group sync.WaitGroup
	defer func() {
		close(release)
		group.Wait()
		if p := pprof.Lookup("goroutineleak"); p == nil || p.Count() != 0 {
			t.Fatal("goroutineleak profile unavailable or contains leaked goroutines")
		}
	}()
	attempted := make(chan struct{})
	if err := stack.Defer("last", func(context.Context) error {
		close(attempted)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := stack.Defer("panic", func(context.Context) error {
		close(started)
		<-release
		panic("internal data")
	}); err != nil {
		t.Fatal(err)
	}
	group.Go(func() {
		err := stack.Close(t.Context())
		if !errors.Is(err, ErrCloserPanic) || strings.Contains(err.Error(), "internal data") {
			t.Errorf("close panic: %v", err)
		}
		<-attempted
	})
	<-started
	ctx, cancel := context.WithTimeout(t.Context(), time.Nanosecond)
	defer cancel()
	if err := stack.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if err := stack.Defer("late", func(context.Context) error { return nil }); !errors.Is(err, ErrStackClosed) {
		t.Fatal(err)
	}
}

func TestStackChecksInputsWithoutConsumingClosers(t *testing.T) {
	var stack Stack
	if err := stack.Defer("", func(context.Context) error { return nil }); !errors.Is(err, ErrInvalidCloser) {
		t.Fatal(err)
	}
	if err := stack.Defer("nil", nil); !errors.Is(err, ErrInvalidCloser) {
		t.Fatal(err)
	}
	var absent context.Context
	if err := stack.Close(absent); !errors.Is(err, ErrNilContext) {
		t.Fatal(err)
	}
	called := false
	if err := stack.Defer("next", func(ctx context.Context) error { called = true; return ctx.Err() }); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := stack.Close(ctx); !errors.Is(err, context.Canceled) || !called {
		t.Fatalf("called=%v err=%v", called, err)
	}
}
