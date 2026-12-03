// Package routes opens a named Amazon Location Routes client.
package routes

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/location/routes"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a profile under aws.location.routes.instances.
type Config struct{ Instance string }

// ConfigError describes invalid provider configuration.
type ConfigError = engine.ConfigError

// DefaultConfig selects the default profile.
func DefaultConfig() Config { return Config{Instance: "default"} }

// Validate checks the profile selection.
func (c Config) Validate() error {
	if c.Instance == "" {
		return &ConfigError{Field: "instance", Reason: "is required"}
	}
	return nil
}

// Open validates the selected profile and constructs a Routes client.
func Open(ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps adapter.Dependencies) (*adapter.Client, error) {
	if ctx == nil || snapshot == nil {
		return nil, &ConfigError{Field: "input", Reason: "context and snapshot are required"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	const section = "aws.location.routes"
	var settings struct {
		TravelMode adapter.TravelMode `mapstructure:"travel_mode"`
		Origin     struct {
			Latitude  float64 `mapstructure:"latitude"`
			Longitude float64 `mapstructure:"longitude"`
		} `mapstructure:"origin"`
	}
	if err := engine.DecodeInstance(snapshot, section, cfg.Instance, &settings); err != nil {
		return nil, err
	}
	origin := section + ".instances." + cfg.Instance + ".origin"
	if !snapshot.Has(origin+".latitude") || !snapshot.Has(origin+".longitude") {
		return nil, &ConfigError{Field: "origin", Reason: "latitude and longitude are required"}
	}
	return adapter.New(session, adapter.Config{
		TravelMode: settings.TravelMode,
		Origin:     &adapter.Position{Latitude: settings.Origin.Latitude, Longitude: settings.Origin.Longitude},
	}, deps)
}
