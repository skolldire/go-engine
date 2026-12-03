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
	"github.com/skolldire/go-engine/telemetry/otel"
	"go.opentelemetry.io/otel/propagation"
)

const orderSavedType = "order.saved"
const orderArchiveTopic = "archive.order.saved"
const orderIndexTopic = "index.order.saved"
const orderRealtimeTopic = "realtime.order.saved"

type orderDestinations struct {
	search, realtime bool
}

var orderTrace = otel.MessagePropagation{Propagator: propagation.TraceContext{}}

type orderSaved struct {
	Trace   map[string]string `json:"trace,omitempty"`
	EventID string            `json:"event_id"`
	ID      string            `json:"id"`
	Order   orderInput        `json:"order"`
}

type orderSavedEnvelope struct {
	Type   string     `json:"type"`
	Detail orderSaved `json:"detail"`
}

func orderDispatcher(pool *atomic.Pool, events eventbridge.Publisher, archive func(context.Context, orderSavedEnvelope) error, index func(context.Context, string) error, notify func(context.Context, orderSavedEnvelope) error) (func(context.Context) error, error) {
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
			ctx = orderTrace.Extract(ctx, event.Headers)
			if event.Topic == orderIndexTopic {
				if index == nil {
					return errors.Join(core.ErrInvalidInput, errors.New("order search is disabled"))
				}
				return index(ctx, event.Key)
			}
			if event.Topic == orderArchiveTopic || event.Topic == orderRealtimeTopic {
				var record orderSavedEnvelope
				if err := json.Unmarshal(event.Body, &record); err != nil {
					return errors.Join(core.ErrInvalidInput, err)
				}
				record.Detail.Trace = event.Headers
				if event.Topic == orderArchiveTopic {
					return archive(ctx, record)
				}
				if notify == nil {
					return errors.Join(core.ErrInvalidInput, errors.New("order notifications are disabled"))
				}
				return notify(ctx, record)
			}
			var saved orderSaved
			if err := json.Unmarshal(event.Body, &saved); err != nil {
				return errors.Join(core.ErrInvalidInput, err)
			}
			saved.Trace = event.Headers
			_, err := events.Publish(ctx, event.Topic, saved)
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
	stream  *orderStream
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
