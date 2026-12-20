package routing_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
	"github.com/skolldire/go-engine/llm/retryafter"
	"github.com/skolldire/go-engine/llm/routing"
)

func TestAdmissionBoundary(t *testing.T) {
	for _, mode := range []string{"cancel", "denied", "deny primary", "budget", "deadline", "duplicate", "callback", "expired"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			now := time.Unix(1000, 0)
			hint := retryafter.Throttle(http.Header{"Retry-After": {now.Add(-time.Minute).UTC().Format(http.TimeFormat)}}, false, now, nil)
			replies := llmtest.Replies{Err: hint}
			if mode == "callback" {
				replies.Chunks = []string{"first", "second"}
			}
			a, b := llmtest.New(replies), llmtest.New(llmtest.Replies{Chunks: []string{"ok"}})
			targets := []routing.Destination{{ID: "A", Client: a}, {ID: "B", Client: b}}
			stop := errors.New("stop")
			wantA, wantB, want := 1, 0, stop
			switch mode {
			case "deny primary":
				wantA = 0
			case "deadline":
				cancel()
				ctx, cancel = context.WithDeadline(t.Context(), now)
				defer cancel()
				wantA, want = 0, context.DeadlineExceeded
			case "budget":
				want = hint
			case "duplicate":
				targets[1].ID = "A"
				wantA, want = 0, llm.ErrInvalidInput
			case "cancel":
				want = context.Canceled
			case "expired":
				wantB, want = 1, nil
			}
			limit := 2
			if mode == "budget" {
				limit = 1
			}
			chunks := 0
			_, err := routing.Stream(ctx, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "test"}}}, targets, limit, func(_ context.Context, id string, _ error) error {
				if id == "A" && mode == "deny primary" {
					return stop
				}
				if id == "B" {
					if mode == "cancel" {
						cancel()
					}
					if mode == "denied" {
						return stop
					}
				}
				return nil
			}, func(string) error {
				chunks++
				if mode == "callback" {
					return stop
				}
				return nil
			})
			if !errors.Is(err, want) || len(a.Calls().Stream) != wantA || len(b.Calls().Stream) != wantB || chunks > 1 {
				t.Fatal(err, chunks)
			}
		})
	}
}

func TestFallbackEvidence(t *testing.T) {
	now := time.Unix(1000, 0)
	hint := func(value string) *llm.ThrottleError {
		h := make(http.Header)
		if value != "" {
			h.Set("Retry-After", value)
		}
		return retryafter.Throttle(h, false, now, errors.New("provider"))
	}
	zero, pending, expired := hint("0"), hint("3"), hint(now.Add(-time.Second).UTC().Format(http.TimeFormat))
	for _, tc := range []struct {
		name    string
		failure error
		chunks  []string
		wantB   int
	}{
		{"invalid input", errors.Join(zero, llm.ErrInvalidInput), nil, 0},
		{"contradictory delays", errors.Join(zero, pending), nil, 0},
		{"pending first", errors.Join(pending, zero), nil, 0},
		{"expired and pending", errors.Join(expired, pending), nil, 0},
		{"unknown failure", errors.Join(zero, errors.New("ambiguous")), nil, 0},
		{"nested throttle", retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, now, pending), nil, 0},
		{"stacked hints", retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, now, pending.Cause), nil, 0},
		{"pending", pending, nil, 0},
		{"refused", errors.Join(zero, llm.ErrRefused), nil, 0},
		{"zero", zero, nil, 1},
		{"expired", expired, nil, 1},
		{"missing", hint(""), nil, 0},
		{"invalid", hint("later"), nil, 0},
		{"partial", zero, []string{"first"}, 0},
		{"canceled", errors.Join(zero, context.Canceled), nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			a := llmtest.New(llmtest.Replies{Err: tc.failure, Chunks: tc.chunks})
			b := llmtest.New(llmtest.Replies{Chunks: []string{"ok"}})
			var output string
			_, err := routing.Stream(ctx, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "test"}}}, []routing.Destination{{ID: "A", Client: a}, {ID: "B", Client: b}}, 2, func(context.Context, string, error) error { return nil }, func(s string) error { output += s; return nil })
			wantOutput := ""
			if tc.wantB == 1 {
				wantOutput = "ok"
			} else if len(tc.chunks) > 0 {
				wantOutput = tc.chunks[0]
			}
			if output != wantOutput {
				t.Fatal(output)
			}
			if x, y := len(a.Calls().Stream), len(b.Calls().Stream); x != 1 || y != tc.wantB || (tc.wantB == 0 && !errors.Is(err, tc.failure)) || (tc.wantB == 1 && err != nil) {
				t.Fatalf("A=%d B=%d err=%v", x, y, err)
			}
		})
	}
}
