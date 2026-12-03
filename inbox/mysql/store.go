// Package mysql implements a transaction-bound inbox store using mysql.
package mysql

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
	table := "`" + cfg.Table + "`"
	store, err := sqlstore.New(tx, cfg.Config, sqlstore.Dialect{
		Insert:  fmt.Sprintf(`INSERT INTO %s (consumer_key,event_key,fingerprint,owner_token,expires_us) VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE consumer_key=consumer_key`, table),
		Lookup:  fmt.Sprintf(`SELECT fingerprint,owner_token FROM %s WHERE consumer_key=? AND event_key=? FOR UPDATE`, table),
		Cleanup: fmt.Sprintf(`DELETE FROM %s WHERE expires_us<=? ORDER BY expires_us LIMIT ?`, table),
		Now:     `SELECT TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6))`,
	})
	if err != nil {
		return nil, err
	}
	return &Store{store}, nil
}
