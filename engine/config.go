package engine

import (
	"context"
	"strings"

	"github.com/skolldire/go-engine/config"
)

// Config is the configuration loader policy selected in the application.
type Config = config.Config

// ConfigError reports invalid loader settings or instance paths.
type ConfigError = config.ConfigError

// Dependencies supplies explicit configuration sources and an optional resolver.
type Dependencies = config.Dependencies

// DefaultConfig provides the strict configuration loader defaults.
func DefaultConfig() Config { return config.DefaultConfig() }

// Load builds an immutable configuration snapshot from the caller's sources.
func Load(ctx context.Context, cfg Config, deps Dependencies) (*config.Snapshot, error) {
	loader, err := config.New(cfg, deps)
	if err != nil {
		return nil, err
	}
	return loader.Load(ctx)
}

// InstanceNames lists the names under section.instances in lexical order.
// Section can be a dotted path such as "aws.queue".
func InstanceNames(snapshot *config.Snapshot, section string) ([]string, error) {
	return snapshot.Keys(section + ".instances")
}

// DecodeInstance strictly decodes section.instances.name into target,
// preserving defaults already present in target for absent fields.
func DecodeInstance(snapshot *config.Snapshot, section, name string, target any) error {
	if name == "" || strings.IndexFunc(name, invalidNameRune) >= 0 {
		return &ConfigError{Field: "instance", Reason: "requires a single lower-case path segment"}
	}
	return snapshot.Decode(section+".instances."+name, target)
}

func invalidNameRune(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' && r != '-'
}
