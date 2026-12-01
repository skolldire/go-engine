// Command example composes the real SQLite backend and atomic transaction boundary.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/skolldire/go-engine/database/sqlite"
)

func main() {
	cfg := sqlite.DefaultConfig()
	cfg.Path = ":memory:"
	p, e := sqlite.Open(context.Background(), cfg)
	if e != nil {
		panic(e)
	}
	defer func() { _ = p.Close() }()
	if e = p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
		if _, e := tx.ExecContext(ctx, "CREATE TABLE sample (value INTEGER)"); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, "INSERT INTO sample VALUES (?)", 42)
		return e
	}); e != nil {
		panic(e)
	}
	var value int
	if e = p.DB().QueryRow("SELECT value FROM sample").Scan(&value); e != nil || value != 42 {
		panic("transaction did not roundtrip")
	}
	fmt.Println("sqlite and atomic transaction composed")
}
