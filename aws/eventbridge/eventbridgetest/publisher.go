// Package eventbridgetest provides an in-memory EventBridge publisher.
package eventbridgetest

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/eventbridge"
)

// Published contains the event ID, detail type and captured JSON.
type Published struct {
	ID, DetailType, Detail string
}

// Publisher records events in memory.
type Publisher struct {
	mu     sync.Mutex
	events []Published
}

var _ eventbridge.Publisher = (*Publisher)(nil)

// New returns an empty publisher.
func New() *Publisher { return &Publisher{} }

// Publish records an event without sending it to AWS.
func (p *Publisher) Publish(ctx context.Context, detailType string, value any) (string, error) {
	if ctx == nil || strings.TrimSpace(detailType) == "" {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	detail, err := json.Marshal(value)
	if err != nil {
		return "", errors.Join(core.ErrInvalidInput, err)
	}
	if detail[0] != '{' {
		return "", core.ErrInvalidInput
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	id := strconv.Itoa(len(p.events) + 1)
	p.events = append(p.events, Published{ID: id, DetailType: detailType, Detail: string(detail)})
	return id, nil
}

// Events returns a snapshot of the recorded events.
func (p *Publisher) Events() []Published {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Published(nil), p.events...)
}
