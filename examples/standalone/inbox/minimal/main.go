package main

import (
	"fmt"

	"github.com/skolldire/go-engine/inbox"
)

func main() {
	cfg := inbox.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
