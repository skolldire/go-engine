package main

import "github.com/skolldire/go-engine/engine/providers/aws/sts"

func main() {
	if err := sts.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
