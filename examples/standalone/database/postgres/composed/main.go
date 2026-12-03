// Command example demonstrates explicit SQL assembly without engine.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/skolldire/go-engine/database/postgres"
	"github.com/skolldire/go-engine/health"
	"net"
	"os"
	"strconv"
)

func main() {
	if addr := os.Getenv("GO_ENGINE_TEST_POSTGRES_ADDR"); addr != "" {
		runReal(addr)
		return
	}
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

func runReal(addr string) {
	host, portText, e := net.SplitHostPort(addr)
	if e != nil {
		panic(e)
	}
	port, e := strconv.Atoi(portText)
	if e != nil {
		panic(e)
	}
	native, e := pgx.ParseConfig("sslmode=disable")
	if e != nil {
		panic(e)
	}
	c := postgres.DefaultConfig()
	c.Host = host
	c.Port = port
	c.Database = "l11"
	c.Username = "l11"
	c.Password = "l11test"
	c.TLSMode = "disable"
	pool, e := postgres.Open(context.Background(), c, postgres.Dependencies{ConnConfig: native})
	if e != nil {
		panic(e)
	}
	defer func() { _ = pool.Close() }()
	reg, e := health.New(health.DefaultConfig())
	if e != nil {
		panic(e)
	}
	if e = reg.Register("sql", pool); e != nil {
		panic(e)
	}
	if _, e = reg.Ready(context.Background()); e != nil {
		panic(e)
	}
	if e = pool.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
		var n int
		return tx.QueryRowContext(ctx, "SELECT 42").Scan(&n)
	}); e != nil {
		panic(e)
	}
	fmt.Println("real SQL transaction and health composition passed")
}
