package main

import (
	"database/sql"
	"fmt"

	"github.com/skolldire/go-engine/database/gorm/mysql"
)

func main() {
	pool, err := sql.Open("mysql", "")
	if err != nil {
		panic(err)
	}
	defer func() { _ = pool.Close() }()
	dialect, err := mysql.New(pool, mysql.DefaultConfig())
	if err != nil {
		panic(err)
	}
	fmt.Println(dialect.Name())
}
