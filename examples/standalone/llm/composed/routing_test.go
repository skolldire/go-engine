package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
	"github.com/skolldire/go-engine/llm/retryafter"
)

func route(id string, now time.Time, reply llmtest.Replies) candidate {
	d := target{model: id, region: "local", protocol: "chat-sse"}
	return candidate{d, llmtest.New(reply), []evidence{{d, "fixture", now, now.Add(time.Hour), true}}}
}
func TestGenerationAffinity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	now := time.Unix(1000, 0)
	r := routes{now: func() time.Time { return now }, authorize: func(context.Context, target) error { return nil }}
	a := route("A", now, llmtest.Replies{Chunks: []string{"A", "A"}})
	b := route("B", now, llmtest.Replies{Chunks: []string{"B"}})
	if err := r.publish(ctx, a); err != nil {
		t.Fatal(err)
	}
	req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hello"}}}
	started, resume, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		var output string
		_, err := r.stream(ctx, req, 1, func(s string) error {
			if output == "" {
				close(started)
				select {
				case <-resume:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			output += s
			return nil
		})
		if output != "AA" {
			err = errors.New("generation changed during stream")
		}
		done <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := r.publish(ctx, b); err != nil {
		t.Fatal(err)
	}
	c := route("C", now, llmtest.Replies{})
	c.destination.profile = "different"
	if r.publish(ctx, c) == nil {
		t.Fatal("wrong profile")
	}
	c.destination.profile = ""
	c.facts[0].expires = now
	if r.publish(ctx, c) == nil {
		t.Fatal("expired evidence")
	}
	c.facts = append(b.facts, c.facts...)
	if r.publish(ctx, c) == nil {
		t.Fatal("foreign evidence")
	}
	c = route("C", now, llmtest.Replies{})
	conflict := c.facts[0]
	conflict.supported = false
	c.facts = append(c.facts, conflict)
	if r.publish(ctx, c) == nil {
		t.Fatal("contradiction")
	}
	check := func(want string) {
		t.Helper()
		var got string
		_, err := r.stream(ctx, req, 1, func(s string) error { got += s; return nil })
		if err != nil || got != want {
			t.Fatal(err, got)
		}
	}
	check("B")
	close(resume)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := r.publish(ctx, a); err != nil {
		t.Fatal(err)
	}
	check("AA")
}
func TestFallbackBoundary(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, tc := range []struct {
		name        string
		chunks      []string
		err         error
		limit, want int
	}{
		{"missing", nil, &llm.ThrottleError{}, 2, 0},
		{"explicit zero", nil, retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, now, nil), 2, 1},
		{"delay", nil, &llm.ThrottleError{RetryAfter: time.Minute}, 2, 0},
		{"visible", []string{"partial"}, retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, now, nil), 2, 0},
		{"budget", nil, retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, now, nil), 1, 0},
		{"timeout", nil, context.DeadlineExceeded, 2, 0},
		{"blocked", nil, llm.ErrFiltered, 2, 0},
		{"unknown", nil, errors.New("503"), 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			r := routes{now: func() time.Time { return now }, authorize: func(context.Context, target) error { return nil }}
			a := route("A", now, llmtest.Replies{Err: tc.err, Chunks: tc.chunks})
			b := route("B", now, llmtest.Replies{Chunks: []string{"ok"}})
			if err := r.publish(ctx, a, b); err != nil {
				t.Fatal(err)
			}
			req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "test"}}}
			_, err := r.stream(ctx, req, tc.limit, func(string) error { return nil })
			if (err == nil) != (tc.want == 1) || len(b.provider.(*llmtest.Provider).Calls().Stream) != tc.want {
				t.Fatal(err)
			}
			r.authorize = func(context.Context, target) error { return errors.New("policy unavailable") }
			if _, err := r.stream(ctx, req, 2, func(string) error { return nil }); err == nil || len(a.provider.(*llmtest.Provider).Calls().Stream) != 1 {
				t.Fatal("policy bypass")
			}
		})
	}
}
