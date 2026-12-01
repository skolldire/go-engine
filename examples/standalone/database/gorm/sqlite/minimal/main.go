package main

import (
	"database/sql"
	"fmt"

	"github.com/skolldire/go-engine/database/gorm/sqlite"
)

func main() {
	pool, err := sql.Open("sqlite3", "")
	if err != nil {
		panic(err)
	}
	defer func() { _ = pool.Close() }()
	dialect, err := sqlite.New(pool, sqlite.DefaultConfig())
	if err != nil {
		panic(err)
	}
	fmt.Println(dialect.Name())
}
