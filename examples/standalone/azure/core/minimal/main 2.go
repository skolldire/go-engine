package main

import (
	"log"

	azure "github.com/skolldire/go-engine/azure/core"
)

func main() {
	session, err := azure.New(azure.DefaultConfig(), azure.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := session.TokenSource(azure.CognitiveServicesScope); err != nil {
		log.Fatal(err)
	}
}
