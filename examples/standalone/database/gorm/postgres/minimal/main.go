package main

import (
	"database/sql"
	"fmt"

	"github.com/skolldire/go-engine/database/gorm/postgres"
)

func main() {
	pool, err := sql.Open("pgx", "")
	if err != nil {
		panic(err)
	}
	defer func() { _ = pool.Close() }()
	dialect, err := postgres.New(pool, postgres.DefaultConfig())
	if err != nil {
		panic(err)
	}
	fmt.Println(dialect.Name())
}
