// Package sqlstore implements shared SQL outbox writer and worker behavior.
package sqlstore

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"strconv"
	"time"

	"github.com/skolldire/go-engine/outbox"
)

// DBTX is the SQL execution surface shared by a pool and transaction.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Dialect holds the SQL statements selected by the adapter.
type Dialect struct{ Insert, Get, Claim, Lease, Ack, Fail, Park, Cleanup, Owner, Now string }

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,62}$`)

// ValidateTable checks that a table name can be included as a SQL identifier.
func ValidateTable(table string) error {
	if !identifier.MatchString(table) {
		return &outbox.ConfigError{Field: "Table", Reason: "requires a SQL identifier up to 63 ASCII characters"}
	}
	return nil
}

// Writer appends events in the caller transaction.
type Writer struct {
	db       DBTX
	sql      Dialect
	maxBytes int64
}

// NewWriter constructs a transaction-scoped writer.
func NewWriter(db DBTX, dialect Dialect, maxBytes int64) (*Writer, error) {
	if db == nil || (reflect.ValueOf(db).Kind() == reflect.Pointer && reflect.ValueOf(db).IsNil()) {
		return nil, &outbox.ConfigError{Field: "DBTX", Reason: "transaction required"}
	}
	if maxBytes <= 0 {
		return nil, &outbox.ConfigError{Field: "MaxEventBytes", Reason: "must be positive"}
	}
	return &Writer{db, dialect, maxBytes}, nil
}

// Append adds an event to the outbox.
func (w *Writer) Append(ctx context.Context, event outbox.Event) error {
	if ctx == nil {
		return outbox.ErrInvalidEvent
	}
	if err := event.Validate(w.maxBytes); err != nil {
		return err
	}
	if len(event.Headers) == 0 {
		event.Headers = map[string]string{}
	}
	headers, err := json.Marshal(event.Headers)
	if err != nil {
		return err
	}
	body := event.Body
	if body == nil {
		body = []byte{}
	}

	_, err = w.db.ExecContext(ctx, w.sql.Insert, []byte(event.ID), []byte(event.Topic), []byte(event.Key),
		[]byte(event.ContentType), strconv.FormatUint(event.Sequence, 10), body, headers)
	if err != nil {
		return err
	}

	var topic, key, content, priorBody, priorHeaders []byte
	var sequence string
	err = w.db.QueryRowContext(ctx, w.sql.Get, []byte(event.ID)).Scan(&topic, &key, &content, &sequence, &priorBody, &priorHeaders)
	if err != nil {
		return err
	}
	if string(topic) != event.Topic || string(key) != event.Key || string(content) != event.ContentType ||
		sequence != strconv.FormatUint(event.Sequence, 10) || !bytes.Equal(priorBody, body) || !bytes.Equal(priorHeaders, headers) {
		return outbox.ErrConflict
	}
	return nil
}

// Pool supplies an explicit transaction for claiming events.
type Pool interface {
	Tx(context.Context, *sql.TxOptions, func(context.Context, *sql.Tx) error) error
	DB() *sql.DB
}

// Store implements the backing operations for the selected dialect.
type Store struct {
	pool  Pool
	sql   Dialect
	lease time.Duration
}

// NewStore constructs a store for the outbox worker.
func NewStore(pool Pool, dialect Dialect, lease time.Duration) (*Store, error) {
	if pool == nil || (reflect.ValueOf(pool).Kind() == reflect.Pointer && reflect.ValueOf(pool).IsNil()) {
		return nil, &outbox.ConfigError{Field: "Pool", Reason: "pool required"}
	}
	if lease <= 0 {
		return nil, &outbox.ConfigError{Field: "LeaseDuration", Reason: "must be positive"}
	}
	return &Store{pool: pool, sql: dialect, lease: lease}, nil
}

// LeaseDuration returns the configured lease duration.
func (s *Store) LeaseDuration() time.Duration { return s.lease }

// Claim records whether a request was newly reserved and its current state.
func (s *Store) Claim(ctx context.Context, limit int) ([]outbox.Leased, error) {
	if ctx == nil || limit <= 0 {
		return nil, outbox.ErrInvalidEvent
	}
	var leases []outbox.Leased
	err := s.pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		var err error
		leases, err = s.selectPending(ctx, tx, limit)
		if err != nil || len(leases) == 0 {
			return err
		}
		var now int64
		if err := tx.QueryRowContext(ctx, s.sql.Now).Scan(&now); err != nil {
			return err
		}
		expiry := now + int64((s.lease-1)/time.Microsecond+1)
		for i := range leases {
			event := &leases[i]
			event.Token = rand.Text()
			event.ExpiresAt = time.UnixMicro(expiry).UTC()
			event.Attempt++
			if _, err := tx.ExecContext(ctx, s.sql.Lease, event.Token, expiry, []byte(event.Event.ID)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return leases, nil
}

func (s *Store) selectPending(ctx context.Context, tx *sql.Tx, limit int) (leases []outbox.Leased, err error) {
	rows, err := tx.QueryContext(ctx, s.sql.Claim, limit)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var lease outbox.Leased
		var id, topic, key, content, headers []byte
		var sequence string
		if err := rows.Scan(&id, &topic, &key, &content, &sequence, &lease.Event.Body, &headers, &lease.Attempt); err != nil {
			return nil, err
		}
		lease.Event.ID, lease.Event.Topic, lease.Event.Key, lease.Event.ContentType = string(id), string(topic), string(key), string(content)
		lease.Event.Sequence, err = strconv.ParseUint(sequence, 10, 64)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(headers, &lease.Event.Headers); err != nil {
			return nil, err
		}
		leases = append(leases, lease)
	}
	return leases, rows.Err()
}

// Ack marks a leased event published.
func (s *Store) Ack(ctx context.Context, token string) error {
	return s.transition(ctx, token, s.sql.Ack, token)
}

// Fail releases a failed lease for a later attempt.
func (s *Store) Fail(ctx context.Context, token string, cause error, next time.Time) error {
	stamp := next.UnixMicro()
	if next.IsZero() || !time.UnixMicro(stamp).Equal(next.Truncate(time.Microsecond)) {
		return outbox.ErrInvalidEvent
	}
	return s.transition(ctx, token, s.sql.Fail, stamp, failureKind(cause), token)
}

// Park marks a leased event for operator review.
func (s *Store) Park(ctx context.Context, token string, cause error) error {
	return s.transition(ctx, token, s.sql.Park, failureKind(cause), token)
}

func (s *Store) transition(ctx context.Context, token, query string, args ...any) error {
	if ctx == nil {
		return outbox.ErrInvalidEvent
	}
	if token == "" {
		return outbox.ErrStaleOwner
	}
	db := s.pool.DB()
	result, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 1 {
		return nil
	}
	var expired bool
	err = db.QueryRowContext(ctx, s.sql.Owner, token).Scan(&expired)
	if errors.Is(err, sql.ErrNoRows) {
		return outbox.ErrStaleOwner
	}
	if err != nil {
		return err
	}
	if expired {
		return outbox.ErrLeaseExpired
	}
	return outbox.ErrStaleOwner
}

// Cleanup removes a bounded number of terminal outcomes before an explicit cutoff.
func (s *Store) Cleanup(ctx context.Context, before time.Time, limit int) (int64, error) {
	if ctx == nil || before.IsZero() || limit <= 0 {
		return 0, outbox.ErrInvalidEvent
	}
	if _, ok := ctx.Deadline(); !ok {
		return 0, errors.Join(outbox.ErrInvalidEvent, errors.New("cleanup deadline required"))
	}
	result, err := s.pool.DB().ExecContext(ctx, s.sql.Cleanup, before.UnixMicro(), limit)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func failureKind(err error) string {
	switch {
	case errors.Is(err, outbox.ErrMaxAttempts):
		return "max_attempts"
	case errors.Is(err, outbox.ErrInvalidEvent):
		return "invalid_event"
	case errors.Is(err, outbox.ErrPublishUnknown):
		return "publish_unknown"
	default:
		return "publish_failed"
	}
}

var _ outbox.Writer = (*Writer)(nil)
var _ outbox.Store = (*Store)(nil)
