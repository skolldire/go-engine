package main

import (
	"context"
	"errors"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/routing"
)

// The application owns evidence and authorization. A route is bound to a
// configured client by the composition root, never selected by prompt text.
type target struct{ model, region, profile, protocol string }
type evidence struct {
	destination       target
	source            string
	observed, expires time.Time
	supported         bool
}
type candidate struct {
	destination target
	provider    llm.ChatProvider
	facts       []evidence
}
type routes struct {
	current   atomic.Pointer[[]candidate]
	now       func() time.Time
	authorize func(context.Context, target) error
}

func (r *routes) check(ctx context.Context, c candidate) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d := c.destination
	if d.model == "" || d.region == "" || c.provider == nil || r.authorize == nil || r.now == nil {
		return errors.New("invalid stream route")
	}
	if d.protocol != "converse-stream" && d.protocol != "chat-sse" {
		return llm.ErrUnsupported
	}
	if err := r.authorize(ctx, d); err != nil {
		return err
	}
	now := r.now()
	var yes, no bool
	for _, f := range c.facts {
		if f.destination != d || f.source == "" || f.observed.IsZero() || f.observed.After(now) || !now.Before(f.expires) {
			continue
		}
		if f.supported {
			yes = true
		} else {
			no = true
		}
	}
	if yes == no {
		return errors.New("stream capability unknown or contradictory")
	}
	if no {
		return llm.ErrUnsupported
	}
	return nil
}

// Clients borrow transports from the process. A stream retains its snapshot
// until it exits. No generation owns a resource that needs closing.
func (r *routes) publish(ctx context.Context, candidates ...candidate) error {
	if len(candidates) == 0 {
		return errors.New("missing stream route")
	}
	next := make([]candidate, len(candidates))
	seen := make(map[target]bool)
	for i, c := range candidates {
		if seen[c.destination] {
			return errors.New("duplicate stream route")
		}
		seen[c.destination] = true
		if err := r.check(ctx, c); err != nil {
			return err
		}
		next[i] = c
		next[i].facts = append([]evidence(nil), c.facts...)
	}
	r.current.Store(&next)
	return nil
}

// Use the same admission policy for the primary and every alternative.
func (r *routes) stream(ctx context.Context, req llm.ChatRequest, limit int, yield func(string) error) (llm.Summary, error) {
	list := r.current.Load()
	if list == nil {
		return llm.Summary{}, llm.ErrInvalidInput
	}
	destinations := make([]routing.Destination, len(*list))
	byID := make(map[string]candidate)
	for i, c := range *list {
		id := strconv.Itoa(i)
		byID[id] = c
		destinations[i] = routing.Destination{ID: id, Client: c.provider}
	}
	return routing.Stream(ctx, req, destinations, limit, func(ctx context.Context, id string, _ error) error { return r.check(ctx, byID[id]) }, yield)
}
