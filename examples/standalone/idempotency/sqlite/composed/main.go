package main

import (
	"context"
	"database/sql"
	"log"

	"github.com/skolldire/go-engine/database/sqlite"
	"github.com/skolldire/go-engine/idempotency"
	store "github.com/skolldire/go-engine/idempotency/sqlite"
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
	request := idempotency.Request{Scope: "orders", Key: "42", Fingerprint: "payload-hash"}
	for range 2 {
		check(pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
			keys, err := store.New(tx, store.DefaultConfig())
			if err != nil {
				return err
			}
			claim, err := keys.Claim(ctx, request)
			if err != nil {
				return err
			}
			if claim.Acquired {
				return keys.Complete(ctx, claim.Token, []byte("204"))
			}
			if string(claim.Record.Response) != "204" {
				log.Fatal("expected the stored response")
			}
			return nil
		}))
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
