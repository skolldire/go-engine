package main

import "github.com/skolldire/go-engine/aws/firehose"

func main() {
	cfg := firehose.DefaultConfig()
	cfg.StreamName = "order-archive"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
