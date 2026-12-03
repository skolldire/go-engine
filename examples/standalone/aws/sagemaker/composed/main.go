package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/sagemaker"
)

type features struct {
	WaitMinutes int `json:"wait_minutes"`
	ReopenCount int `json:"reopen_count"`
}
type prediction struct {
	Score float64 `json:"score"`
}

func main() {
	name := os.Getenv("SAGEMAKER_ENDPOINT_NAME")
	if name == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	client, err := sagemaker.New(session, sagemaker.Config{EndpointName: name})
	if err != nil {
		log.Fatal(err)
	}
	result, err := sagemaker.InvokeJSON[features, prediction](ctx, client, features{WaitMinutes: 3, ReopenCount: 2})
	if err != nil {
		log.Fatal(err)
	}
	log.Print(result.Score)
}
