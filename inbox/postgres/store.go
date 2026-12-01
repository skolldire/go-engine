// Package postgres implements a transaction-bound inbox store using postgres.
package postgres

import (
	"fmt"

	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/inbox"
	"github.com/skolldire/go-engine/inbox/internal/sqlstore"
)

// Config holds settings for the operation.
type Config struct {
	inbox.Config
	Table string `mapstructure:"table" json:"table"`
}

// DefaultConfig returns the default settings for this package.
func DefaultConfig() Config {
	return Config{Config: inbox.DefaultConfig(), Table: "inbox"}
}

// Validate checks the literal values before using them.
func (c Config) Validate() error {
	if err := sqlstore.ValidateTable(c.Table); err != nil {
		return err
	}
	return c.Config.Validate()
}

// Store implements the backing operations for the selected dialect.
type Store struct{ *sqlstore.Store }

// New borrows the caller's transaction. Apply schema.sql before using it.
func New(tx atomic.DBTX, cfg Config) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	table := "\"" + cfg.Table + "\""
	store, err := sqlstore.New(tx, cfg.Config, sqlstore.Dialect{
		Insert:  fmt.Sprintf(`INSERT INTO %s (consumer_key,event_key,fingerprint,owner_token,expires_us) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (consumer_key,event_key) DO NOTHING`, table),
		Lookup:  fmt.Sprintf(`SELECT fingerprint,owner_token FROM %s WHERE consumer_key=$1 AND event_key=$2 FOR UPDATE`, table),
		Cleanup: fmt.Sprintf(`DELETE FROM %[1]s WHERE (consumer_key,event_key) IN (SELECT consumer_key,event_key FROM %[1]s WHERE expires_us<=$1 ORDER BY expires_us LIMIT $2 FOR UPDATE SKIP LOCKED)`, table),
		Now:     `SELECT (EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint`,
	})
	if err != nil {
		return nil, err
	}
	return &Store{store}, nil
}
