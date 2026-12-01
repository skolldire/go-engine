// Command example demonstrates explicit SQL assembly without engine.
package main

import (
	"fmt"
	"github.com/skolldire/go-engine/database/mysql"
)

func main() {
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
