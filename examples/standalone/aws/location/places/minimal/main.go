package main

import "github.com/skolldire/go-engine/aws/location/places"

func main() {
	cfg := places.Config{Countries: []string{"USA"}, MaxResults: 1}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
