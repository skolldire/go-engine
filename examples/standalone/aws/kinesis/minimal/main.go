package main

import "github.com/skolldire/go-engine/aws/kinesis"

func main() {
	cfg := kinesis.DefaultConfig()
	cfg.Name = "order-changes"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
