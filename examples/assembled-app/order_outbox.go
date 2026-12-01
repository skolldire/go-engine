package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"time"

	"github.com/skolldire/go-engine/aws/appconfig"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/eventbridge"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/outbox"
	outboxsqlite "github.com/skolldire/go-engine/outbox/sqlite"
	"github.com/skolldire/go-engine/presets/httpapi"
)

const orderSavedType = "order.saved"

type orderSaved struct {
	EventID string     `json:"event_id"`
	ID      string     `json:"id"`
	Order   orderInput `json:"order"`
}

func orderDispatcher(pool *atomic.Pool, events eventbridge.Publisher) (func(context.Context) error, error) {
	store, err := outboxsqlite.NewStore(pool, outboxsqlite.DefaultStoreConfig())
	if err != nil {
		return nil, err
	}
	cfg := outbox.DefaultConfig()
	cfg.BatchSize, cfg.MaxAttempts = 1, 5
	cfg.MaxEventBytes = outboxsqlite.DefaultConfig().MaxEventBytes
	cfg.LeaseDuration, cfg.LeaseMargin = store.LeaseDuration(), time.Second
	cfg.PublishTimeout, cfg.AckTimeout = 5*time.Second, 2*time.Second
	deps := outbox.Dependencies{
		Store: store,
		Publisher: outbox.PublisherFunc(func(ctx context.Context, event outbox.Event) error {
			_, err := events.Publish(ctx, event.Topic, json.RawMessage(event.Body))
			return err
		}),
		NextAttempt: func(attempt int, err error) (time.Time, bool) {
			return time.Now().Add(time.Duration(attempt) * time.Second), errors.Is(err, core.ErrInvalidInput)
		},
	}
	return func(ctx context.Context) error { return outbox.Dispatch(ctx, cfg, deps) }, nil
}

// application runs HTTP and the background event workers within one lifetime.
type application struct {
	http    *httpapi.Application
	workers []func(context.Context) error
	policy  *appconfig.Client[approvalPolicy]
}

func (a *application) Run(ctx context.Context) error {
	return a.run(ctx, a.http.Run)
}

func (a *application) RunListeners(ctx context.Context, api, operations net.Listener) error {
	return a.run(ctx, func(ctx context.Context) error { return a.http.RunListeners(ctx, api, operations) })
}

func (a *application) run(ctx context.Context, serve func(context.Context) error) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	done := make(chan error, len(a.workers))
	for _, worker := range a.workers {
		go func() {
			err := worker(ctx)
			if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
				err = nil
			}
			done <- err
			stop()
		}()
	}
	err := serve(ctx)
	stop()
	for range a.workers {
		err = errors.Join(err, <-done)
	}
	return err
}
