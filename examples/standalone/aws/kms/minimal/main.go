package main

import "github.com/skolldire/go-engine/aws/kms"

func main() {
	cfg := kms.DefaultConfig()
	cfg.Alias = "alias/order-notes"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
