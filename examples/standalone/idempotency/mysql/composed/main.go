package main

import (
	"fmt"

	"github.com/skolldire/go-engine/idempotency/mysql"
)

func main() {
	cfg := mysql.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
