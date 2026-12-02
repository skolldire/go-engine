package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/rds"
)

func main() {
	host := os.Getenv("RDS_HOST")
	if host == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	signer, err := rds.New(session, rds.Config{Host: host, Username: os.Getenv("RDS_USER"), Port: 5432})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := signer.Token(ctx); err != nil {
		log.Fatal(err)
	}
	log.Print("RDS token signed")
}
