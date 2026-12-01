package main

import (
	"context"
	"database/sql"
	"log"

	"github.com/skolldire/go-engine/database/sqlite"
	"github.com/skolldire/go-engine/outbox"
	store "github.com/skolldire/go-engine/outbox/sqlite"
)

func main() {
	ctx := context.Background()
	cfg := sqlite.DefaultConfig()
	cfg.Path = ":memory:"
	pool, err := sqlite.Open(ctx, cfg)
	check(err)
	defer func() { check(pool.Close()) }()
	_, err = pool.DB().ExecContext(ctx, store.Schema())
	check(err)
	check(pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		writer, err := store.NewWriter(tx, store.DefaultConfig())
		if err != nil {
			return err
		}
		return outbox.AppendJSON(ctx, writer, outbox.Event{ID: "order-42", Topic: "order.saved"}, struct{ ID int }{ID: 42})
	}))
	worker, err := store.NewStore(pool, store.DefaultStoreConfig())
	check(err)
	entries, err := worker.Claim(ctx, 1)
	check(err)
	if len(entries) != 1 || entries[0].Event.ID != "order-42" {
		log.Fatal("expected a committed outbox event")
	}
	check(worker.Ack(ctx, entries[0].Token))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
