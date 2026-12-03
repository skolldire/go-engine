package main

import (
	"context"
	"database/sql"
	"log"

	"github.com/skolldire/go-engine/database/sqlite"
	store "github.com/skolldire/go-engine/inbox/sqlite"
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
	_, err = pool.DB().ExecContext(ctx, "CREATE TABLE projection (id TEXT PRIMARY KEY)")
	check(err)
	for range 2 {
		check(pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
			inbox, err := store.New(tx, store.DefaultConfig())
			if err != nil {
				return err
			}
			fresh, err := inbox.Accept(ctx, "projection", "event-42", "fingerprint-42")
			if err != nil || !fresh {
				return err
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO projection (id) VALUES (?)", "order-42")
			return err
		}))
	}
	var count int
	check(pool.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM projection").Scan(&count))
	if count != 1 {
		log.Fatal("expected one projection update")
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
