// Package routing composes authorized, independently configured chat providers.
package routing

import (
	"context"
	"errors"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/retryafter"
)

// Destination identifies one physical route. Use stable, unique IDs.
type Destination struct {
	ID     string
	Client llm.ChatProvider
}

// Stream tries each candidate at most once within one caller deadline.
// Admit must check residency, authorization, controls, capacity and any
// outstanding effects before each send. It receives the prior throttle on
// fallback. Only a confirmed zero or expired hint permits immediate fallback.
func Stream(ctx context.Context, req llm.ChatRequest, destinations []Destination, limit int, admit func(context.Context, string, error) error, yield func(string) error) (llm.Summary, error) {
	var result llm.Summary
	if ctx == nil || admit == nil || yield == nil || limit < 1 || len(destinations) == 0 {
		return result, llm.ErrInvalidInput
	}
	if _, ok := ctx.Deadline(); !ok {
		return result, llm.ErrInvalidInput
	}
	if err := req.Validate(); err != nil {
		return result, err
	}
	seen := make(map[string]bool)
	for _, d := range destinations {
		if d.ID == "" || seen[d.ID] || d.Client == nil {
			return result, llm.ErrInvalidInput
		}
		seen[d.ID] = true
	}
	var err error
	for _, d := range destinations[:min(limit, len(destinations))] {
		if e := ctx.Err(); e != nil {
			return result, e
		}
		if e := admit(ctx, d.ID, err); e != nil {
			return result, e
		}
		if e := ctx.Err(); e != nil {
			return result, e
		}
		visible := false
		result, err = d.Client.Stream(ctx, req, func(s string) error { visible = true; return yield(s) })
		if visible || ctx.Err() != nil || !canSwitch(err) {
			break
		}
	}
	return result, err
}

func canSwitch(err error) bool {
	// A switch needs a single unambiguous cause. ThrottleError itself
	// unwraps to a sentinel and its cause, so follow its Cause explicitly.
	var throttle *llm.ThrottleError
	for current := err; current != nil; {
		switch e := current.(type) { //nolint:errorlint // Inspect each node directly so errors.As cannot skip a branch.
		case *llm.ThrottleError:
			if e == nil || throttle != nil || e.RetryAfter != 0 {
				return false
			}
			throttle = e
			current = e.Cause
		case interface{ Unwrap() []error }:
			children := e.Unwrap()
			if len(children) != 1 {
				return false
			}
			current = children[0]
		default:
			current = errors.Unwrap(current)
		}
	}
	if throttle == nil {
		return false
	}
	for _, terminal := range []error{llm.ErrInvalidInput, llm.ErrInvalidResponse, llm.ErrFiltered, llm.ErrRefused, llm.ErrTimeout, llm.ErrUnsupported, llm.ErrTruncated, context.Canceled, context.DeadlineExceeded} {
		if errors.Is(err, terminal) {
			return false
		}
	}
	state := retryafter.Inspect(throttle.Cause)
	return state == retryafter.Immediate || state == retryafter.Expired
}
