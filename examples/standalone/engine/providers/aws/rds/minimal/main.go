package main

import "github.com/skolldire/go-engine/engine/providers/aws/rds"

func main() {
	if err := rds.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
