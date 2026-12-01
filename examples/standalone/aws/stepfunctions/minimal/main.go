package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/skolldire/go-engine/aws/stepfunctions"
	"github.com/skolldire/go-engine/aws/stepfunctions/stepfunctionstest"
)

type order struct{ ID string }

func main() {
	ctx := context.Background()
	workflow := stepfunctionstest.New(func(input json.RawMessage) stepfunctions.Execution {
		return stepfunctions.Execution{Status: stepfunctions.Succeeded, Output: input}
	})
	id, err := workflow.Start(ctx, "approval", order{ID: "42"})
	if err != nil {
		log.Fatal(err)
	}
	execution, err := workflow.Describe(ctx, id)
	if err != nil {
		log.Fatal(err)
	}
	result, err := stepfunctions.Result[order](execution)
	if err != nil || result.ID != "42" {
		log.Fatalf("unexpected result %+v: %v", result, err)
	}
}
