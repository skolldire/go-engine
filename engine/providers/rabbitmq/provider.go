// Package rabbitmq builds a named rabbitmq adapter for an application composition root.
package rabbitmq

import (
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	broker "github.com/skolldire/go-engine/messaging/rabbitmq"
)

// ConfigKey identifies the configuration section containing named instances.
const ConfigKey = "rabbitmq"

// New builds the selected instance, giving ownership to the caller.
func New(snapshot *config.Snapshot, name string, deps broker.Dependencies) (*broker.Client, error) {
	cfg := broker.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, ConfigKey, name, &cfg); err != nil {
		return nil, err
	}
	return broker.New(cfg, deps)
}
