package main

import "github.com/skolldire/go-engine/engine/providers/aws/opensearch"

func main() {
	if err := opensearch.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
