// Package postgres implements the outbox writer and leased store for postgres.
package postgres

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
	table = "\"" + table + "\""
	return sqlstore.Dialect{
		Insert:  fmt.Sprintf(`INSERT INTO %s (event_id,topic,event_key,content_type,sequence_num,body,headers,available_us) VALUES ($1,$2,$3,$4,$5,$6,$7,(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint) ON CONFLICT (event_id) DO NOTHING`, table),
		Get:     fmt.Sprintf(`SELECT topic,event_key,content_type,sequence_num,body,headers FROM %s WHERE event_id=$1 FOR UPDATE`, table),
		Claim:   fmt.Sprintf(`SELECT event_id,topic,event_key,content_type,sequence_num,body,headers,attempt FROM %s WHERE state='pending' AND available_us<=(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint AND (lease_until_us IS NULL OR lease_until_us<=(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint) ORDER BY available_us,event_id LIMIT $1 FOR UPDATE SKIP LOCKED`, table),
		Lease:   fmt.Sprintf(`UPDATE %s SET owner_token=$1,lease_until_us=$2,attempt=attempt+1 WHERE event_id=$3`, table),
		Ack:     fmt.Sprintf(`UPDATE %s SET state='acked',terminal_us=(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint,owner_token=NULL,lease_until_us=NULL,last_error=NULL WHERE owner_token=$1 AND lease_until_us>(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint AND state='pending'`, table),
		Fail:    fmt.Sprintf(`UPDATE %s SET available_us=$1,last_error=$2,owner_token=NULL,lease_until_us=NULL WHERE owner_token=$3 AND lease_until_us>(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint AND state='pending'`, table),
		Park:    fmt.Sprintf(`UPDATE %s SET state='parked',terminal_us=(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint,last_error=$1,owner_token=NULL,lease_until_us=NULL WHERE owner_token=$2 AND lease_until_us>(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint AND state='pending'`, table),
		Cleanup: fmt.Sprintf(`DELETE FROM %[1]s WHERE event_id IN (SELECT event_id FROM %[1]s WHERE state IN ('acked','parked') AND terminal_us<$1 ORDER BY terminal_us LIMIT $2 FOR UPDATE SKIP LOCKED)`, table),
		Owner:   fmt.Sprintf(`SELECT lease_until_us<=(EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint FROM %s WHERE owner_token=$1`, table),
		Now:     `SELECT (EXTRACT(EPOCH FROM clock_timestamp()) * 1000000)::bigint`,
	}
}
