// Package pubsubtest provides an in-memory publisher.
package pubsubtest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
)

// Notification holds a captured topic or SMS notification.
type Notification struct {
	Destination, Body string
	Attributes        map[string]string
}

// Publisher sends outbox events through the application broker.
type Publisher struct {
	mu   sync.Mutex
	sent []Notification
}

// New constructs an instance with caller-supplied settings.
func New() *Publisher { return &Publisher{} }

// Publish records a topic notification.
func (p *Publisher) Publish(ctx context.Context, topic string, value any, attributes map[string]string) (string, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return p.add(ctx, Notification{topic, string(body), maps.Clone(attributes)})
}

// SMS records a text notification.
func (p *Publisher) SMS(ctx context.Context, phone, text string) (string, error) {
	return p.add(ctx, Notification{phone, text, nil})
}
func (p *Publisher) add(ctx context.Context, msg Notification) (string, error) {
	if ctx == nil || msg.Destination == "" || msg.Body == "" {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sent = append(p.sent, msg)
	return fmt.Sprint(len(p.sent)), nil
}

// Notifications returns an independent copy of captured messages.
func (p *Publisher) Notifications() []Notification {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Notification, len(p.sent))
	for i, msg := range p.sent {
		out[i] = msg
		out[i].Attributes = maps.Clone(msg.Attributes)
	}
	return out
}
