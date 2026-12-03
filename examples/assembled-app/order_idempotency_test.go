package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/presets/full"
	"github.com/skolldire/go-engine/validation"
	"github.com/skolldire/go-engine/validation/playground"
)

func TestPutIdempotencyKey(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	db.SetMaxOpenConns(1)
	pool, err := atomic.Borrow(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buildRoutes(t.Context(), full.Resources{SQL: pool}, nil, orderDestinations{}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	validator, err := playground.New(validation.DefaultConfig(), validation.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	h := handler{db: pool, validate: validator, cache: func(context.Context, string, []byte) error { return nil }}
	put := func(key, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/orders/42", strings.NewReader(body))
		r.SetPathValue("id", "42")
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		record := httptest.NewRecorder()
		h.put(record, r)
		return record
	}
	original := put("key-42", `{"sku":"book","quantity":2}`)
	if original.Code != http.StatusNoContent {
		t.Fatalf("original PUT: %d %s", original.Code, original.Body)
	}
	if conflict := put("key-42", `{"sku":"book","quantity":3}`); conflict.Code != http.StatusConflict {
		t.Fatalf("key reused with different content: HTTP %d", conflict.Code)
	}
	if changed := put("", `{"sku":"book","quantity":4}`); changed.Code != http.StatusNoContent {
		t.Fatalf("separate update: HTTP %d", changed.Code)
	}
	replay := put("key-42", `{"quantity":2,"sku":"book"}`)
	if replay.Code != original.Code || replay.Body.String() != original.Body.String() {
		t.Fatalf("replay: HTTP %d, body %q", replay.Code, replay.Body)
	}
	var body string
	if err := db.QueryRowContext(t.Context(), "SELECT body FROM orders WHERE id='42'").Scan(&body); err != nil || body != `{"sku":"book","quantity":4}` {
		t.Fatalf("replay overwrote the newer order: %s %v", body, err)
	}
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM outbox").Scan(&count); err != nil || count != 4 {
		t.Fatalf("outbox count %d: %v", count, err)
	}
}
