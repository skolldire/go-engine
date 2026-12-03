package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/elasticache"
)

func main() {
	name := os.Getenv("ELASTICACHE_NAME")
	if name == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	signer, err := elasticache.New(session, elasticache.Config{CacheName: name, Username: os.Getenv("ELASTICACHE_USER"), Serverless: os.Getenv("ELASTICACHE_SERVERLESS") == "true"})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := signer.Token(ctx); err != nil {
		log.Fatal(err)
	}
	log.Print("ElastiCache token signed")
}
