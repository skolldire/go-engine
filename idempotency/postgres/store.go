// Package postgres implements a transaction-bound idempotency store using postgres.
package postgres

import (
	"fmt"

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
	return Config{Config: idempotency.DefaultConfig(), Table: "idempotency_keys"}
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
		Insert:    fmt.Sprintf(`INSERT INTO %s (scope_key, request_key, fingerprint, state, version, owner_token, expires_us) VALUES ($1,$2,$3,'in_progress',1,$4,$5) ON CONFLICT (scope_key,request_key) DO NOTHING`, table),
		Lookup:    fmt.Sprintf(`SELECT fingerprint,state,version,owner_token,response,expires_us FROM %s WHERE scope_key=$1 AND request_key=$2`, table),
		Lock:      fmt.Sprintf(`SELECT fingerprint,state,version,owner_token,response,expires_us FROM %s WHERE scope_key=$1 AND request_key=$2 FOR UPDATE`, table),
		Complete:  fmt.Sprintf(`UPDATE %s SET response=$1, expires_us=$2, state='completed', owner_token=NULL, version=version+1 WHERE owner_token=$3 AND state='in_progress'`, table),
		Uncertain: fmt.Sprintf(`UPDATE %s SET state='uncertain', owner_token=NULL, version=version+1 WHERE owner_token=$1 AND state='in_progress'`, table),
		Cleanup:   fmt.Sprintf(`DELETE FROM %[1]s WHERE (scope_key,request_key) IN (SELECT scope_key,request_key FROM %[1]s WHERE state='completed' AND expires_us<=$1 ORDER BY expires_us LIMIT $2 FOR UPDATE SKIP LOCKED)`, table),
		Now:       `SELECT (EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint`,
	})
	if err != nil {
		return nil, err
	}
	return &Store{store}, nil
}
