// Package sqlite implements a transaction-bound SQLite idempotency store.
package sqlite

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/idempotency"
	"github.com/skolldire/go-engine/idempotency/internal/sqlstore"
)

// Config holds settings for the operation.
type Config struct {
	idempotency.Config
	Table string `mapstructure:"table" json:"table"`
}

// DefaultConfig returns the default settings for this package.
func DefaultConfig() Config {
	return Config{Config: idempotency.Config{Retention: 24 * time.Hour, MaxResponseBytes: 64 << 10}, Table: "idempotency_keys"}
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

//go:embed schema.sql
var schema string

// Schema returns the idempotent schema for the default table.
func Schema() string { return schema }

// New borrows the caller's transaction. Apply schema.sql before using it.
func New(tx atomic.DBTX, cfg Config) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	table := "\"" + cfg.Table + "\""
	store, err := sqlstore.New(tx, cfg.Config, sqlstore.Dialect{
		Insert:    fmt.Sprintf(`INSERT INTO %s (scope_key, request_key, fingerprint, state, version, owner_token, expires_us) VALUES (?,?,?,'in_progress',1,?,?) ON CONFLICT (scope_key,request_key) DO NOTHING`, table),
		Lookup:    fmt.Sprintf(`SELECT fingerprint,state,version,owner_token,response,expires_us FROM %s WHERE scope_key=? AND request_key=?`, table),
		Lock:      fmt.Sprintf(`SELECT fingerprint,state,version,owner_token,response,expires_us FROM %s WHERE scope_key=? AND request_key=?`, table),
		Complete:  fmt.Sprintf(`UPDATE %s SET response=?, expires_us=?, state='completed', owner_token=NULL, version=version+1 WHERE owner_token=? AND state='in_progress'`, table),
		Uncertain: fmt.Sprintf(`UPDATE %s SET state='uncertain', owner_token=NULL, version=version+1 WHERE owner_token=? AND state='in_progress'`, table),
		Cleanup:   fmt.Sprintf(`DELETE FROM %[1]s WHERE (scope_key,request_key) IN (SELECT scope_key,request_key FROM %[1]s WHERE state='completed' AND expires_us<=? ORDER BY expires_us LIMIT ?)`, table),
		Now:       `SELECT CAST(ROUND(unixepoch('subsec') * 1000000) AS INTEGER)`,
	})
	if err != nil {
		return nil, err
	}
	return &Store{store}, nil
}
