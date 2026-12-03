// Command example demonstrates explicit SQL assembly without engine.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/skolldire/go-engine/database/mysql"
	"github.com/skolldire/go-engine/health"
	"net"
	"os"
	"strconv"
)

func main() {
	if addr := os.Getenv("GO_ENGINE_TEST_MYSQL_ADDR"); addr != "" {
		runReal(addr)
		return
	}
	c := mysql.DefaultConfig()
	c.Host = "localhost"
	c.Database = "example"
	c.Username = "example"
	c.TLSMode = "disable"
	if _, e := mysql.Connector(c, mysql.Dependencies{}); e != nil {
		panic(e)
	}
	fmt.Println("mysql explicit connector; real transactions in harness/sql-integration")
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
	c := mysql.DefaultConfig()
	c.Host = host
	c.Port = port
	c.Database = "l11"
	c.Username = "l11"
	c.Password = "l11test"
	c.TLSMode = "disable"
	pool, e := mysql.Open(context.Background(), c, mysql.Dependencies{})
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
