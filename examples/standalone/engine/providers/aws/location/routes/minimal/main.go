package main

import "github.com/skolldire/go-engine/engine/providers/aws/location/routes"

func main() {
	if err := routes.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
