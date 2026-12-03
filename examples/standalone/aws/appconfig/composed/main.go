package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"

	"github.com/skolldire/go-engine/aws/appconfig"
	"github.com/skolldire/go-engine/aws/core"
)

type policy struct {
	Required *bool `json:"require_approval"`
}

func main() {
	cfg := appconfig.DefaultConfig()
	cfg.Application = os.Getenv("APP_CONFIG_APPLICATION")
	cfg.Environment = os.Getenv("APP_CONFIG_ENVIRONMENT")
	cfg.Profile = os.Getenv("APP_CONFIG_PROFILE")
	if cfg.Application == "" {
		return
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	client, err := appconfig.Open(ctx, session, cfg, appconfig.Dependencies[policy]{Validate: func(p policy) error {
		if p.Required == nil {
			return errors.New("require_approval is required")
		}
		return nil
	}})
	if err != nil {
		log.Fatal(err)
	}
	current, err := client.Current()
	if err != nil {
		log.Fatal(err)
	}
	log.Print("initial require_approval: ", *current.Required)
	if err := client.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
