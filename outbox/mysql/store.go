// Package mysql implements the outbox writer and leased store for mysql.
package mysql

import (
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
func DefaultConfig() WriterConfig { return WriterConfig{Table: "outbox"} }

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
func DefaultStoreConfig() StoreConfig { return StoreConfig{Table: "outbox"} }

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

// NewStore borrows a pool for short worker transactions. It starts no goroutines.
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

func queries(table string) sqlstore.Dialect {
	table = "`" + table + "`"
	return sqlstore.Dialect{
		Insert:  fmt.Sprintf(`INSERT INTO %s (event_id,topic,event_key,content_type,sequence_num,body,headers,available_us) VALUES (?,?,?,?,?,?,?,TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6))) ON DUPLICATE KEY UPDATE event_id=event_id`, table),
		Get:     fmt.Sprintf(`SELECT topic,event_key,content_type,sequence_num,body,headers FROM %s WHERE event_id=? FOR UPDATE`, table),
		Claim:   fmt.Sprintf(`SELECT event_id,topic,event_key,content_type,sequence_num,body,headers,attempt FROM %s WHERE state='pending' AND available_us<=TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)) AND (lease_until_us IS NULL OR lease_until_us<=TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6))) ORDER BY available_us,event_id LIMIT ? FOR UPDATE SKIP LOCKED`, table),
		Lease:   fmt.Sprintf(`UPDATE %s SET owner_token=?,lease_until_us=?,attempt=attempt+1 WHERE event_id=?`, table),
		Ack:     fmt.Sprintf(`UPDATE %s SET state='acked',terminal_us=TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)),owner_token=NULL,lease_until_us=NULL,last_error=NULL WHERE owner_token=? AND lease_until_us>TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)) AND state='pending'`, table),
		Fail:    fmt.Sprintf(`UPDATE %s SET available_us=?,last_error=?,owner_token=NULL,lease_until_us=NULL WHERE owner_token=? AND lease_until_us>TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)) AND state='pending'`, table),
		Park:    fmt.Sprintf(`UPDATE %s SET state='parked',terminal_us=TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)),last_error=?,owner_token=NULL,lease_until_us=NULL WHERE owner_token=? AND lease_until_us>TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)) AND state='pending'`, table),
		Cleanup: fmt.Sprintf(`DELETE FROM %s WHERE state IN ('acked','parked') AND terminal_us<? ORDER BY terminal_us LIMIT ?`, table),
		Owner:   fmt.Sprintf(`SELECT lease_until_us<=TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6)) FROM %s WHERE owner_token=?`, table),
		Now:     `SELECT TIMESTAMPDIFF(MICROSECOND, '1970-01-01 00:00:00', UTC_TIMESTAMP(6))`,
	}
}
