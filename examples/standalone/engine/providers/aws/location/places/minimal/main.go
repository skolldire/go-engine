package main

import "github.com/skolldire/go-engine/engine/providers/aws/location/places"

func main() {
	if err := places.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
