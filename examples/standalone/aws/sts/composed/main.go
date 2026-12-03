package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/sts"
)

func main() {
	roleARN := os.Getenv("UPLOAD_ROLE_ARN")
	if roleARN == "" {
		return
	}
	ctx := context.Background()
	source, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	session, err := sts.AssumeRole(ctx, source, sts.Config{RoleARN: roleARN})
	if err != nil {
		log.Fatal(err)
	}
	log.Print("Role session established in ", session.Region())
}
