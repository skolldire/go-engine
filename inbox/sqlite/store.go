// Package sqlite implements a transaction-bound SQLite inbox.
package sqlite

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/inbox"
	"github.com/skolldire/go-engine/inbox/internal/sqlstore"
)

// Config selects the inbox table and event retention.
type Config struct {
	inbox.Config
	Table string `mapstructure:"table" json:"table"`
}

// DefaultConfig selects the default table and a seven-day retention period.
func DefaultConfig() Config {
	cfg := inbox.DefaultConfig()
	cfg.Retention = 7 * 24 * time.Hour
	return Config{Config: cfg, Table: "inbox"}
}

// Validate checks the table name and inbox settings.
func (c Config) Validate() error {
	if err := sqlstore.ValidateTable(c.Table); err != nil {
		return err
	}
	return c.Config.Validate()
}

// Store registers incoming events through the supplied transaction.
type Store struct{ *sqlstore.Store }

//go:embed schema.sql
var schema string

// Schema returns the idempotent schema for the default inbox table.
func Schema() string { return schema }

// New borrows the caller's write transaction. Apply the schema first.
func New(tx atomic.DBTX, cfg Config) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	table := "\"" + cfg.Table + "\""
	store, err := sqlstore.New(tx, cfg.Config, sqlstore.Dialect{
		Insert:  fmt.Sprintf(`INSERT INTO %s (consumer_key,event_key,fingerprint,owner_token,expires_us) VALUES (?,?,?,?,?) ON CONFLICT(consumer_key,event_key) DO NOTHING`, table),
		Lookup:  fmt.Sprintf(`SELECT fingerprint,owner_token FROM %s WHERE consumer_key=? AND event_key=?`, table),
		Cleanup: fmt.Sprintf(`DELETE FROM %[1]s WHERE (consumer_key,event_key) IN (SELECT consumer_key,event_key FROM %[1]s WHERE expires_us<=? ORDER BY expires_us LIMIT ?)`, table),
		Now:     `SELECT CAST(ROUND(unixepoch('subsec') * 1000000) AS INTEGER)`,
	})
	if err != nil {
		return nil, err
	}
	return &Store{store}, nil
}
