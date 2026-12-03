package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/skolldire/go-engine/aws/eventbridge"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/inbox"
	inboxsqlite "github.com/skolldire/go-engine/inbox/sqlite"
	"github.com/skolldire/go-engine/validation"
	"go.opentelemetry.io/otel/trace"
)

const orderProjectionConsumer = "order-projection"

func orderConsumer(pool *atomic.Pool, inbound queue.Queue, validator validation.Validator, tracer trace.Tracer) func(context.Context) error {
	return func(ctx context.Context) error {
		options := queue.DefaultConsumeOptions()
		options.Poll = time.Second
		return queue.ConsumeJSON(ctx, inbound, func(ctx context.Context, message queue.Message[eventbridge.Envelope[orderSaved]]) error {
			ctx = orderTrace.Extract(ctx, message.Body.Detail.Trace)
			ctx, span := tracer.Start(ctx, "order.projection", trace.WithSpanKind(trace.SpanKindConsumer))
			defer span.End()
			if message.Body.DetailType != orderSavedType || message.Body.Detail.ID == "" {
				return inbox.ErrInvalidEvent
			}
			if err := validator.Struct(ctx, message.Body.Detail.Order); err != nil {
				return err
			}
			return applySavedOrder(ctx, pool, message.Body.Detail)
		}, options)
	}
}

func applySavedOrder(ctx context.Context, pool *atomic.Pool, event orderSaved) error {
	event.Trace = nil
	encoded, err := json.Marshal(event)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(encoded)
	return pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		store, err := inboxsqlite.New(tx, inboxsqlite.DefaultConfig())
		if err != nil {
			return err
		}
		fresh, err := store.Accept(ctx, orderProjectionConsumer, event.EventID, hex.EncodeToString(digest[:]))
		if err != nil || !fresh {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO order_projection (order_id, applied) VALUES (?,1)
			ON CONFLICT(order_id) DO UPDATE SET applied=order_projection.applied+1`, event.ID)
		return err
	})
}
