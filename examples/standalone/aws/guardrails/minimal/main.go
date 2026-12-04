package main

import (
	"fmt"

	"github.com/skolldire/go-engine/aws/guardrails"
)

func main() {
	cfg := guardrails.Config{ID: "example", Version: "1"}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	fmt.Println("Guardrail configuration is valid")
}
