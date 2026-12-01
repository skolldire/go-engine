// Package sqlstore implements the inbox SQL state shared by both SQL adapters.
package sqlstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"reflect"
	"regexp"
	"time"

	"github.com/skolldire/go-engine/inbox"
)

// DBTX is the SQL execution surface shared by a pool and transaction.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Dialect holds the SQL statements selected by the adapter.
type Dialect struct{ Insert, Lookup, Cleanup, Now string }

// Store implements the backing operations for the selected dialect.
type Store struct {
	db  DBTX
	cfg inbox.Config
	sql Dialect
}

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,62}$`)

// ValidateTable checks that a table name can be included as a SQL identifier.
func ValidateTable(table string) error {
	if !identifier.MatchString(table) {
		return &inbox.ConfigError{Field: "Table", Reason: "requires a SQL identifier up to 63 ASCII characters"}
	}
	return nil
}

// New constructs an instance with caller-supplied settings.
func New(db DBTX, cfg inbox.Config, dialect Dialect) (*Store, error) {
	if db == nil || (reflect.ValueOf(db).Kind() == reflect.Pointer && reflect.ValueOf(db).IsNil()) {
		return nil, &inbox.ConfigError{Field: "DBTX", Reason: "transaction required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Store{db, cfg, dialect}, nil
}

// Accept claims a message inside the caller transaction.
func (s *Store) Accept(ctx context.Context, consumerID, eventID, fingerprint string) (bool, error) {
	if ctx == nil || len(consumerID) == 0 || len(consumerID) > s.cfg.MaxKeyBytes ||
		len(eventID) == 0 || len(eventID) > s.cfg.MaxKeyBytes || len(fingerprint) == 0 || len(fingerprint) > s.cfg.MaxKeyBytes {
		return false, inbox.ErrInvalidEvent
	}

	now, err := s.now(ctx)
	if err != nil {
		return false, err
	}
	token := rand.Text()
	consumer, event := []byte(consumerID), []byte(eventID)
	expires := now + int64((s.cfg.Retention-1)/time.Microsecond+1)
	if _, err := s.db.ExecContext(ctx, s.sql.Insert, consumer, event, []byte(fingerprint), token, expires); err != nil {
		return false, err
	}

	var priorFingerprint []byte
	var priorToken string
	if err := s.db.QueryRowContext(ctx, s.sql.Lookup, consumer, event).Scan(&priorFingerprint, &priorToken); err != nil {
		return false, err
	}
	if string(priorFingerprint) != fingerprint {
		return false, inbox.ErrConflict
	}
	return priorToken == token, nil
}

// Cleanup deletes a bounded batch of accepted events after their retention expires.
func (s *Store) Cleanup(ctx context.Context, limit int) (int64, error) {
	if ctx == nil || limit <= 0 {
		return 0, inbox.ErrInvalidEvent
	}
	if _, ok := ctx.Deadline(); !ok {
		return 0, errors.Join(inbox.ErrInvalidEvent, errors.New("cleanup deadline required"))
	}
	now, err := s.now(ctx)
	if err != nil {
		return 0, err
	}
	result, err := s.db.ExecContext(ctx, s.sql.Cleanup, now, limit)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) now(ctx context.Context) (int64, error) {
	var now int64
	err := s.db.QueryRowContext(ctx, s.sql.Now).Scan(&now)
	return now, err
}

var _ inbox.Store = (*Store)(nil)
