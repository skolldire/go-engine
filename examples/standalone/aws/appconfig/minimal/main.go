package main

import (
	"context"
	"errors"
	"log"

	"github.com/skolldire/go-engine/aws/appconfig"
)

type policy struct{ Required bool }

func main() {
	cfg := appconfig.DefaultConfig()
	_, err := appconfig.Open(context.Background(), nil, cfg, appconfig.Dependencies[policy]{})
	var invalid *appconfig.ConfigError
	if !errors.As(err, &invalid) || invalid.Field != "application" {
		log.Fatalf("expected a missing application error: %v", err)
	}
}
