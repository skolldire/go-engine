// Command example demonstrates explicit SQL assembly without engine.
package main

import (
	"context"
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
	var n int
	if e = p.DB().QueryRow("SELECT 42").Scan(&n); e != nil || n != 42 {
		panic("roundtrip failed")
	}
	fmt.Println("sqlite native pool")
}
