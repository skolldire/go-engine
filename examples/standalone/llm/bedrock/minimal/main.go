package main

import (
	"context"
	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm/bedrock"
	"log"
	"os"
)

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "amazon.nova-lite-v1:0"})
	if err != nil {
		log.Fatal(err)
	}
	_, err = bedrock.New(native)
	if err != nil {
		log.Fatal(err)
	}
}
