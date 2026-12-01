// Command example demonstrates explicit SQL assembly without engine.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/skolldire/go-engine/database/sqlite"
)

func main() {
	c := sqlite.DefaultConfig()
	c.Path = ":memory:"
	p, e := sqlite.Open(context.Background(), c)
	if e != nil {
		panic(e)
	}
	defer func() { _ = p.Close() }()
	e = p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
		_, e := tx.ExecContext(ctx, "CREATE TABLE sample (id INTEGER)")
		return e
	})
	if e != nil {
		panic(e)
	}
	fmt.Println("atomic composed with real SQLite")
}
