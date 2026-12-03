package main

import "github.com/skolldire/go-engine/aws/opensearch"

func main() {
	cfg := opensearch.Config{Endpoint: "https://search.example.com", Index: "orders"}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
