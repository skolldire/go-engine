// Package sqlstore implements the common transactional idempotency state machine for SQL adapters.
package sqlstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"reflect"
	"regexp"
	"time"

	"github.com/skolldire/go-engine/idempotency"
)

// DBTX is the SQL execution surface shared by a pool and transaction.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Dialect holds the SQL statements selected by the adapter.
type Dialect struct {
	Insert, Lookup, Lock, Complete, Uncertain, Cleanup, Now string
}

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,62}$`)

// ValidateTable checks that a table name can be included as a SQL identifier.
func ValidateTable(table string) error {
	if !identifier.MatchString(table) {
		return &idempotency.ConfigError{Field: "Table", Reason: "requires a SQL identifier up to 63 ASCII characters"}
	}
	return nil
}

// Store implements the backing operations for the selected dialect.
type Store struct {
	db  DBTX
	cfg idempotency.Config
	sql Dialect
}

// New constructs an instance with caller-supplied settings.
func New(db DBTX, cfg idempotency.Config, dialect Dialect) (*Store, error) {
	if db == nil || (reflect.ValueOf(db).Kind() == reflect.Pointer && reflect.ValueOf(db).IsNil()) {
		return nil, &idempotency.ConfigError{Field: "DBTX", Reason: "transaction required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Store{db: db, cfg: cfg, sql: dialect}, nil
}

// Claim records whether a request was newly reserved and its current state.
func (s *Store) Claim(ctx context.Context, req idempotency.Request) (idempotency.Claim, error) {
	if err := req.Validate(); err != nil {
		return idempotency.Claim{}, err
	}
	now, err := s.now(ctx)
	if err != nil {
		return idempotency.Claim{}, err
	}
	token := rand.Text()
	_, err = s.db.ExecContext(ctx, s.sql.Insert, []byte(req.Scope), []byte(req.Key), []byte(req.Fingerprint), token, expiry(now, s.cfg.Retention))
	if err != nil {
		return idempotency.Claim{}, err
	}
	record, owner, err := s.record(ctx, s.sql.Lock, req)
	claim := idempotency.Claim{Record: record}
	if err != nil {
		return claim, err
	}
	switch record.State {
	case idempotency.StateCompleted:
		return claim, nil
	case idempotency.StateUncertain:
		return claim, idempotency.ErrUncertain
	case idempotency.StateInProgress:
		if owner != token {
			return claim, idempotency.ErrInProgress
		}
		claim.Acquired, claim.Token = true, token
		return claim, nil
	default:
		return claim, errors.New("unknown idempotency state")
	}
}

// Complete records a response for subsequent attempts.
func (s *Store) Complete(ctx context.Context, token string, response []byte) error {
	if int64(len(response)) > s.cfg.MaxResponseBytes {
		return idempotency.ErrResponseTooLarge
	}
	if token == "" {
		return idempotency.ErrStaleOwner
	}
	now, err := s.now(ctx)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, s.sql.Complete, response, expiry(now, s.cfg.Retention), token))
}

// MarkUncertain records an operation with an unknown outcome.
func (s *Store) MarkUncertain(ctx context.Context, token string) error {
	if ctx == nil {
		return idempotency.ErrInvalidRequest
	}
	if token == "" {
		return idempotency.ErrStaleOwner
	}
	return affected(s.db.ExecContext(ctx, s.sql.Uncertain, token))
}

// Lookup loads the state for a request key.
func (s *Store) Lookup(ctx context.Context, req idempotency.Request) (idempotency.Record, error) {
	if err := req.Validate(); err != nil {
		return idempotency.Record{}, err
	}
	record, _, err := s.record(ctx, s.sql.Lookup, req)
	return record, err
}

// Cleanup deletes a bounded batch of completed records whose retention elapsed.
func (s *Store) Cleanup(ctx context.Context, limit int) (int64, error) {
	if ctx == nil || limit <= 0 {
		return 0, idempotency.ErrInvalidRequest
	}
	if _, ok := ctx.Deadline(); !ok {
		return 0, errors.Join(idempotency.ErrInvalidRequest, errors.New("cleanup deadline required"))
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

func (s *Store) record(ctx context.Context, query string, req idempotency.Request) (idempotency.Record, string, error) {
	var record idempotency.Record
	if ctx == nil {
		return record, "", idempotency.ErrInvalidRequest
	}
	var fingerprint []byte
	var owner sql.NullString
	var expires int64
	err := s.db.QueryRowContext(ctx, query, []byte(req.Scope), []byte(req.Key)).Scan(&fingerprint, &record.State, &record.Version, &owner, &record.Response, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return idempotency.Record{}, "", idempotency.ErrNotFound
	}
	if err != nil {
		return idempotency.Record{}, "", err
	}
	if string(fingerprint) != req.Fingerprint {
		return idempotency.Record{}, "", idempotency.ErrConflict
	}
	record.Request = req
	record.ExpiresAt = time.UnixMicro(expires).UTC()
	return record, owner.String, nil
}

func (s *Store) now(ctx context.Context) (int64, error) {
	if ctx == nil {
		return 0, idempotency.ErrInvalidRequest
	}
	var microseconds int64
	err := s.db.QueryRowContext(ctx, s.sql.Now).Scan(&microseconds)
	return microseconds, err
}

func expiry(now int64, retention time.Duration) int64 {
	// Round up so a positive duration below one database tick remains positive.
	return now + int64((retention-1)/time.Microsecond+1)
}

func affected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return idempotency.ErrStaleOwner
	}
	return nil
}

var _ idempotency.Store = (*Store)(nil)
