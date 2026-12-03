package main

import "github.com/skolldire/go-engine/engine/providers/aws/kinesis"

func main() {
	if err := kinesis.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
