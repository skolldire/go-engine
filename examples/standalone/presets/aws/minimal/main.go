package main

import (
	"fmt"

	"github.com/skolldire/go-engine/presets/aws"
)

func main() {
	cfg := aws.DefaultConfig()
	cfg.Section = "aws.session"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	fmt.Println("preset configuration valid")
}
