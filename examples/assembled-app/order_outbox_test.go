package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/inbox"
	"github.com/skolldire/go-engine/presets/full"
)

func TestOrderStorageCreatesEventTables(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	pool, err := atomic.Borrow(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buildRoutes(t.Context(), full.Resources{SQL: pool}, nil, orderDestinations{}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM outbox").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM inbox").Scan(&count); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	event := orderSaved{EventID: "event-42", ID: "42", Order: orderInput{SKU: "book", Quantity: 2}}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_projection_fixture BEFORE INSERT ON order_projection
		BEGIN SELECT RAISE(ABORT, 'fixture projection failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := applySavedOrder(ctx, pool, event); err == nil {
		t.Fatal("projection failure was accepted")
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM inbox").Scan(&count); err != nil || count != 0 {
		t.Fatalf("inbox after projection rollback: count=%d err=%v", count, err)
	}
	if _, err := db.ExecContext(ctx, "DROP TRIGGER reject_projection_fixture"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := applySavedOrder(ctx, pool, event); err != nil {
			t.Fatal(err)
		}
	}
	conflict := event
	conflict.Order.Quantity++
	if err := applySavedOrder(ctx, pool, conflict); !errors.Is(err, inbox.ErrConflict) {
		t.Fatalf("same ID with different content: %v", err)
	}
	assertProjection(t, ctx, db, event)
}

func assertProjection(t *testing.T, ctx context.Context, db *sql.DB, event orderSaved) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(ctx, "SELECT applied FROM order_projection WHERE order_id=?", event.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("projection update count: %d, error %v", count, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM inbox WHERE consumer_key=? AND event_key=?",
		[]byte(orderProjectionConsumer), []byte(event.EventID)).Scan(&count); err != nil || count != 1 {
		t.Fatalf("inbox rows: %d, error %v", count, err)
	}
}
