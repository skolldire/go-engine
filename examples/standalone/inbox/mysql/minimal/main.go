package main

import (
	"fmt"

	"github.com/skolldire/go-engine/inbox/mysql"
)

func main() {
	cfg := mysql.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
