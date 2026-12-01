package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/stepfunctions"
)

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	machine := os.Getenv("GO_ENGINE_STATE_MACHINE_ARN")
	cfg := stepfunctions.DefaultConfig()
	cfg.StateMachineARN = "arn:aws:states:us-east-1:123456789012:stateMachine:orders"
	if machine != "" {
		cfg.StateMachineARN = machine
	}
	workflow, err := stepfunctions.New(session, cfg, stepfunctions.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	if machine != "" {
		id, err := workflow.Start(ctx, "", struct {
			ID string `json:"id"`
		}{"42"})
		if err != nil {
			log.Fatal(err)
		}
		execution, err := workflow.Describe(ctx, id)
		if err != nil {
			log.Fatal(err)
		}
		log.Print(execution.Status)
	}
}
