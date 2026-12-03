package config

import (
	"fmt"

	"github.com/skolldire/go-engine/config/internal/paths"
)

// Keys returns a new, lexicographically ordered slice of immediate map keys.
// An empty section selects the root. Missing sections wrap ErrSectionMissing;
// invalid paths and non-map sections return ConfigError. Snapshots are immutable
// and Keys may be called concurrently with other readers.
func (s *Snapshot) Keys(section string) ([]string, error) {
	if section != "" && !paths.Valid(section) {
		return nil, &ConfigError{section, "invalid section path"}
	}
	n, ok := s.section(section)
	if !ok {
		return nil, fmt.Errorf("%s: %w", section, ErrSectionMissing)
	}
	if n.object == nil {
		return nil, &ConfigError{section, "section must be a map"}
	}
	return sortedKeys(n.object), nil
}
