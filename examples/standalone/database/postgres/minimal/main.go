// Command example demonstrates explicit SQL assembly without engine.
package main

import (
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/skolldire/go-engine/database/postgres"
)

func main() {
	native, e := pgx.ParseConfig("host=localhost sslmode=disable")
	if e != nil {
		panic(e)
	}
	c := postgres.DefaultConfig()
	c.Host = "localhost"
	c.Database = "example"
	c.Username = "example"
	c.TLSMode = "disable"
	if _, e = postgres.Connector(c, postgres.Dependencies{ConnConfig: native}); e != nil {
		panic(e)
	}
	fmt.Println("postgres injected native config; real transactions in harness/sql-integration")
}
