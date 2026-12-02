package main

import "github.com/skolldire/go-engine/aws/location/routes"

func main() {
	cfg := routes.Config{Origin: &routes.Position{Latitude: 47.61, Longitude: -122.335}}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
