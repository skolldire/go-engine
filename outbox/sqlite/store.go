// Package sqlite implements an outbox writer and leased store for SQLite.
package sqlite

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/outbox"
	"github.com/skolldire/go-engine/outbox/internal/sqlstore"
)

// WriterConfig sets the table and event limits used by the writer.
type WriterConfig struct {
	Table         string `mapstructure:"table" json:"table"`
	MaxEventBytes int64  `mapstructure:"max_event_bytes" json:"max_event_bytes"`
}

// DefaultConfig returns the default settings for this package.
func DefaultConfig() WriterConfig { return WriterConfig{Table: "outbox", MaxEventBytes: 64 << 10} }

// Validate checks the literal values before using them.
func (c WriterConfig) Validate() error {
	if err := sqlstore.ValidateTable(c.Table); err != nil {
		return err
	}
	if c.MaxEventBytes <= 0 {
		return &outbox.ConfigError{Field: "MaxEventBytes", Reason: "must be positive"}
	}
	return nil
}

// StoreConfig sets claim and lease policy for the worker store.
type StoreConfig struct {
	Table         string        `mapstructure:"table" json:"table"`
	LeaseDuration time.Duration `mapstructure:"lease_duration" json:"lease_duration"`
}

// DefaultStoreConfig returns worker store defaults.
func DefaultStoreConfig() StoreConfig {
	return StoreConfig{Table: "outbox", LeaseDuration: 30 * time.Second}
}

// Validate checks the literal values before using them.
func (c StoreConfig) Validate() error {
	if err := sqlstore.ValidateTable(c.Table); err != nil {
		return err
	}
	if c.LeaseDuration <= 0 {
		return &outbox.ConfigError{Field: "LeaseDuration", Reason: "must be positive"}
	}
	return nil
}

// Writer appends events in the caller transaction.
type Writer struct{ *sqlstore.Writer }

// Store implements the backing operations for the selected dialect.
type Store struct{ *sqlstore.Store }

// NewWriter borrows the caller's transaction and writes events in that transaction.
func NewWriter(tx atomic.DBTX, cfg WriterConfig) (*Writer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	w, err := sqlstore.NewWriter(tx, queries(cfg.Table), cfg.MaxEventBytes)
	if err != nil {
		return nil, err
	}
	return &Writer{w}, nil
}

// NewStore borrows a pool configured for immediate write transactions.
func NewStore(pool *atomic.Pool, cfg StoreConfig) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	s, err := sqlstore.NewStore(pool, queries(cfg.Table), cfg.LeaseDuration)
	if err != nil {
		return nil, err
	}
	return &Store{s}, nil
}

//go:embed schema.sql
var schema string

// Schema returns the idempotent schema for the default outbox table.
func Schema() string { return schema }

func queries(table string) sqlstore.Dialect {
	table = "\"" + table + "\""
	const now = "CAST(ROUND(unixepoch('subsec') * 1000000) AS INTEGER)"
	return sqlstore.Dialect{
		Insert:  fmt.Sprintf(`INSERT INTO %s (event_id,topic,event_key,content_type,sequence_num,body,headers,available_us) VALUES (?,?,?,?,?,?,?,%s) ON CONFLICT(event_id) DO NOTHING`, table, now),
		Get:     fmt.Sprintf(`SELECT topic,event_key,content_type,sequence_num,body,headers FROM %s WHERE event_id=?`, table),
		Claim:   fmt.Sprintf(`SELECT event_id,topic,event_key,content_type,sequence_num,body,headers,attempt FROM %[1]s WHERE state='pending' AND available_us<=%[2]s AND (lease_until_us IS NULL OR lease_until_us<=%[2]s) ORDER BY available_us,event_id LIMIT ?`, table, now),
		Lease:   fmt.Sprintf(`UPDATE %s SET owner_token=?,lease_until_us=?,attempt=attempt+1 WHERE event_id=?`, table),
		Ack:     fmt.Sprintf(`UPDATE %[1]s SET state='acked',terminal_us=%[2]s,owner_token=NULL,lease_until_us=NULL,last_error=NULL WHERE owner_token=? AND lease_until_us>%[2]s AND state='pending'`, table, now),
		Fail:    fmt.Sprintf(`UPDATE %s SET available_us=?,last_error=?,owner_token=NULL,lease_until_us=NULL WHERE owner_token=? AND lease_until_us>%s AND state='pending'`, table, now),
		Park:    fmt.Sprintf(`UPDATE %[1]s SET state='parked',terminal_us=%[2]s,last_error=?,owner_token=NULL,lease_until_us=NULL WHERE owner_token=? AND lease_until_us>%[2]s AND state='pending'`, table, now),
		Cleanup: fmt.Sprintf(`DELETE FROM %[1]s WHERE event_id IN (SELECT event_id FROM %[1]s WHERE state IN ('acked','parked') AND terminal_us<? ORDER BY terminal_us LIMIT ?)`, table),
		Owner:   fmt.Sprintf(`SELECT lease_until_us<=%s FROM %s WHERE owner_token=?`, now, table),
		Now:     "SELECT " + now,
	}
}
