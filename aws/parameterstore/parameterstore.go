// Package parameterstore maps named parameters to fields in a config source.
package parameterstore

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/skolldire/go-engine/config"
)

// Config maps lower-case dotted configuration fields to parameter names.
type Config struct {
	Bindings map[string]string `mapstructure:"bindings"`
}

// ConfigError reports invalid source configuration.
type ConfigError = config.ConfigError

// DefaultConfig returns an empty binding map for the caller to populate.
func DefaultConfig() Config { return Config{Bindings: make(map[string]string)} }

var fieldPath = regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)*$`)

// Validate rejects empty bindings, invalid paths and conflicting fields.
func (c Config) Validate() error {
	if len(c.Bindings) == 0 {
		return &ConfigError{Field: "bindings", Reason: "at least one parameter binding is required"}
	}
	for _, field := range slices.Sorted(maps.Keys(c.Bindings)) {
		if !fieldPath.MatchString(field) {
			return &ConfigError{Field: "bindings", Reason: "fields must be lower-case dotted configuration paths"}
		}
		name := c.Bindings[field]
		if name == "" || len(name) > 2048 || strings.TrimSpace(name) != name {
			return &ConfigError{Field: field, Reason: "parameter name must be nonempty, trimmed and at most 2048 bytes"}
		}
		for i := strings.LastIndexByte(field, '.'); i >= 0; i = strings.LastIndexByte(field[:i], '.') {
			if _, exists := c.Bindings[field[:i]]; exists {
				return &ConfigError{Field: field, Reason: "conflicts with a parent field binding"}
			}
		}
	}
	return nil
}

// Getter reads a parameter by name. An aws/secrets client implements it.
type Getter interface {
	Get(context.Context, string) (string, error)
}

// Dependencies supplies the borrowed parameter reader.
type Dependencies struct{ Store Getter }

type source struct {
	bindings map[string]string
	fields   []string
	store    Getter
	base     config.Source
}

// New constructs a config source. The caller can merge it after YAML or Viper
// to let Parameter Store supply only the fields listed in Bindings.
func New(cfg Config, deps Dependencies) (config.Source, error) {
	return newSource(nil, cfg, deps)
}

// Decorate adds parameters to a local source. Bound scalar fields take their
// values from Parameter Store.
func Decorate(base config.Source, cfg Config, deps Dependencies) (config.Source, error) {
	if base == nil {
		return nil, &ConfigError{Field: "source", Reason: "local configuration source is required"}
	}
	return newSource(base, cfg, deps)
}

func newSource(base config.Source, cfg Config, deps Dependencies) (config.Source, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Store == nil {
		return nil, &ConfigError{Field: "store", Reason: "parameter reader is required"}
	}
	bindings := maps.Clone(cfg.Bindings)
	return &source{bindings: bindings, fields: slices.Sorted(maps.Keys(bindings)), store: deps.Store, base: base}, nil
}

func (s *source) String() string { return "parameterstore" }

func (s *source) Load(ctx context.Context) (config.Document, error) {
	if ctx == nil {
		return nil, config.ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	document := config.Document{}
	if s.base != nil {
		base, err := s.base.Load(ctx)
		if err != nil {
			return nil, err
		}
		maps.Copy(document, base)
	}
	values := make(map[string]string)
	for _, field := range s.fields {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := s.bindings[field]
		value, exists := values[name]
		if !exists {
			var err error
			value, err = s.store.Get(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("read parameter %q for %s: %w", name, field, err)
			}
			values[name] = value
		}
		parent := map[string]any(document)
		parts := strings.Split(field, ".")
		for _, segment := range parts[:len(parts)-1] {
			var child map[string]any
			switch value := parent[segment].(type) {
			case nil:
			case config.Document:
				child = maps.Clone(map[string]any(value))
			case map[string]any:
				child = maps.Clone(value)
			default:
				return nil, &ConfigError{Field: field, Reason: "parent field must be a configuration map"}
			}
			if child == nil {
				child = make(map[string]any)
			}
			parent[segment] = child
			parent = child
		}
		switch reflect.ValueOf(parent[parts[len(parts)-1]]).Kind() {
		case reflect.Array, reflect.Map, reflect.Slice:
			return nil, &ConfigError{Field: field, Reason: "parameter cannot replace a map or list"}
		}
		// Keep remote strings literal when the configuration loader expands references.
		parent[parts[len(parts)-1]] = strings.ReplaceAll(value, "${", "$${")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return document, nil
}
