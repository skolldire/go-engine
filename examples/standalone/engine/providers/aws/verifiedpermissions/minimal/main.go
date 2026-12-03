package main

import "github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions"

func main() {
	if err := verifiedpermissions.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
