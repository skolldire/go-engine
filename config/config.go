package config

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

var (
	// ErrInvalidConfig identifies invalid configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid configuration")
	// ErrSectionMissing identifies configuration section missing. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrSectionMissing = errors.New("configuration section missing")
	// ErrInvalidDocument identifies invalid configuration document. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidDocument = errors.New("invalid configuration document")
	// ErrLimitExceeded identifies configuration limit exceeded. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrLimitExceeded = errors.New("configuration limit exceeded")
	// ErrUnresolvedReference identifies unresolved configuration reference. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrUnresolvedReference = errors.New("unresolved configuration reference")
	// ErrReferenceNotFound identifies configuration reference not found. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrReferenceNotFound = errors.New("configuration reference not found")
	// ErrReferenceCycle identifies configuration reference cycle. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrReferenceCycle = errors.New("configuration reference cycle")
	// ErrNilContext identifies nil context. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNilContext = errors.New("nil context")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "config " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// MaxSourceBytes bounds source bytes under the enclosing configuration contract.
	MaxSourceBytes int64
	// MaxDepth bounds depth under the enclosing configuration contract.
	MaxDepth int
	// MaxExpansionDepth bounds expansion depth under the enclosing configuration contract.
	MaxExpansionDepth int
	// RejectUnknown requires strict rejection of unknown target fields.
	RejectUnknown bool
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config {
	return Config{MaxSourceBytes: 1 << 20, MaxDepth: 64, MaxExpansionDepth: 8, RejectUnknown: true}
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (c Config) Validate() error {
	switch {
	case c.MaxSourceBytes <= 0:
		return &ConfigError{"max_source_bytes", "must be positive"}
	case c.MaxDepth <= 0:
		return &ConfigError{"max_depth", "must be positive"}
	case c.MaxExpansionDepth <= 0:
		return &ConfigError{"max_expansion_depth", "must be positive"}
	case !c.RejectUnknown:
		return &ConfigError{"reject_unknown", "must be true"}
	}
	return nil
}

// Document is a configuration map copied and normalized by the loader before publication.
type Document map[string]any

// Source loads a configuration document using ctx; the loader copies the returned tree before publication.
type Source interface {
	// Load returns a document or its original failure, honoring ctx cooperatively.
	// The loader copies the document before publishing a snapshot.
	Load(context.Context) (Document, error)
}

// Resolver resolves a named configuration reference using the supplied context, without global lookup in the loader.
type Resolver interface {
	// Resolve retrieves one named reference using ctx; errors retain their cause.
	Resolve(context.Context, string) (string, error)
}

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// Sources contains sources merged in order, with later values winning.
	Sources []Source
	// Resolver is the explicit reference resolver invoked during loading.
	Resolver Resolver
}

// Loader serializes loads and publishes independent immutable snapshots; sources and resolver are explicit dependencies.
type Loader struct {
	cfg      Config
	sources  []Source
	resolver Resolver
	gate     chan struct{}
}

// Snapshot is an immutable successful load. Decode and Keys return independent data and support concurrent readers.
type Snapshot struct {
	root     *node
	revision string
	maxDepth int
}

// New validates explicit configuration and constructs an independent instance. See Dependencies and the module README for transferred versus borrowed resources; caller-specific fields are not defaulted.
func New(cfg Config, deps Dependencies) (*Loader, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	for i, source := range deps.Sources {
		if nilDependency(source) {
			return nil, &ConfigError{fmt.Sprintf("sources[%d]", i), "nil source"}
		}
	}
	if len(deps.Sources) > 0 && int64(len(deps.Sources)) > math.MaxInt64/cfg.MaxSourceBytes {
		return nil, &ConfigError{"sources", "combined byte budget overflows"}
	}
	if deps.Resolver != nil && nilDependency(deps.Resolver) {
		return nil, &ConfigError{"resolver", "nil resolver"}
	}
	return &Loader{cfg: cfg, sources: append([]Source(nil), deps.Sources...), resolver: deps.Resolver, gate: make(chan struct{}, 1)}, nil
}

// Load serializes source loads, merges and resolves their copied trees, and returns an immutable snapshot. Failure publishes no partial snapshot; cancellation is cooperative.
func (l *Loader) Load(ctx context.Context) (*Snapshot, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if l == nil || l.gate == nil {
		return nil, &ConfigError{"loader", "must be initialized"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case l.gate <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-l.gate }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root := &node{object: map[string]*node{}, origin: "loader"}
	for i, source := range l.sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		origin := fmt.Sprintf("source[%d]", i)
		if named, ok := source.(fmt.Stringer); ok {
			origin = named.String()
		}
		doc, err := source.Load(ctx)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", origin, err)
		}
		budget := measure{limit: l.cfg.MaxSourceBytes, maxDepth: l.cfg.MaxDepth, ctx: ctx}
		incoming, err := budget.copy(map[string]any(doc), "", origin, 1)
		if err != nil {
			return nil, err
		}
		if err := merge(root, incoming, ""); err != nil {
			return nil, err
		}
	}
	resolver := expander{ctx: ctx, resolver: l.resolver, maxDepth: l.cfg.MaxExpansionDepth, cache: map[string]resolved{}, active: map[string]bool{}}
	budget := measure{limit: l.cfg.MaxSourceBytes * int64(len(l.sources)), maxDepth: l.cfg.MaxDepth, ctx: ctx}
	if len(l.sources) == 0 {
		budget.limit = l.cfg.MaxSourceBytes
	}
	if err := resolver.walk(root, "", 1, &budget); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, fmt.Errorf("revision: %w", err)
	}
	return &Snapshot{root: root, revision: hex.EncodeToString(id[:]), maxDepth: l.cfg.MaxDepth}, nil
}

// Revision returns the successful snapshot revision, or an empty string for a nil snapshot. Revisions are not content hashes.
func (s *Snapshot) Revision() string {
	if s == nil {
		return ""
	}
	return s.revision
}
