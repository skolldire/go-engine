package main

import "github.com/skolldire/go-engine/engine/providers/aws/firehose"

func main() {
	if err := firehose.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
