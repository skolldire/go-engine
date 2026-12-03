// Package kafka builds a named kafka adapter for an application composition root.
package kafka

import (
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	broker "github.com/skolldire/go-engine/messaging/kafka"
)

// ConfigKey identifies the configuration section containing named instances.
const ConfigKey = "kafka"

// New builds the selected instance, giving ownership to the caller.
func New(snapshot *config.Snapshot, name string, deps broker.Dependencies) (*broker.Client, error) {
	cfg := broker.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, ConfigKey, name, &cfg); err != nil {
		return nil, err
	}
	return broker.New(cfg, deps)
}
