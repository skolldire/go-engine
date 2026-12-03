// Package schedulertest supplies an in-memory scheduler for application tests.
package schedulertest

import (
	"context"
	"encoding/json"
	"maps"
	"sync"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/scheduler"
)

// Delivery describes recorded input without running a timer.
type Delivery struct {
	When time.Time
	JSON string
}

// Scheduler records pending schedules.
type Scheduler struct {
	mu      sync.Mutex
	pending map[string]Delivery
}

var _ scheduler.Scheduler = (*Scheduler)(nil)

// New returns an empty scheduler.
func New() *Scheduler { return &Scheduler{pending: make(map[string]Delivery)} }

// Schedule records a delivery under its cancellation key.
func (s *Scheduler) Schedule(ctx context.Context, name string, when time.Time, payload any) (string, error) {
	if ctx == nil || name == "" || !when.After(time.Now()) {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.pending[name]; exists {
		return "", core.ErrAlreadyExists
	}
	s.pending[name] = Delivery{When: when, JSON: string(body)}
	return name, nil
}

// Cancel removes a pending delivery.
func (s *Scheduler) Cancel(ctx context.Context, name string) error {
	if ctx == nil || name == "" {
		return core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, name)
	return nil
}

// Pending returns a copy of the recorded deliveries.
func (s *Scheduler) Pending() map[string]Delivery {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.pending)
}
