package integration_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/database/sqlite"
	queries "github.com/skolldire/go-engine/harness/sql-integration/fixtures/sqlitequeries"
)

func TestGeneratedSQLC(t *testing.T) {
	c := sqlite.DefaultConfig()
	c.Path = ":memory:"
	p, e := sqlite.Open(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	if _, e = p.DB().Exec("CREATE TABLE fixture_orders (id INTEGER PRIMARY KEY, amount INTEGER NOT NULL)"); e != nil {
		t.Fatal(e)
	}
	q := queries.New(p.DBTX())
	if e = p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
		return q.WithTx(tx).CreateOrder(ctx, queries.CreateOrderParams{ID: 1, Amount: 42})
	}); e != nil {
		t.Fatal(e)
	}
	got, e := q.GetOrder(context.Background(), 1)
	if e != nil || got.Amount != 42 {
		t.Fatal(got, e)
	}
	sentinel := errors.New("abort generated transaction")
	if err := p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
		if e := q.WithTx(tx).CreateOrder(ctx, queries.CreateOrderParams{ID: 2, Amount: 99}); e != nil {
			return e
		}
		return sentinel
	}); err != sentinel {
		t.Fatal("callback identity lost")
	}
	if _, err := q.GetOrder(context.Background(), 2); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("generated rollback or native not-found mismatch", err)
	}

}
