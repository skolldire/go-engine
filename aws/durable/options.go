package durable

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/outbox"
)

const creationKey = "durable#create"

var (
	// ErrCreateConflict identifies an aggregate reserved with a different request.
	ErrCreateConflict = errors.New("durable: aggregate creation conflicts with existing state")
	// ErrReservedKey identifies an application write to a durable row.
	ErrReservedKey = errors.New("durable: application action targets a reserved key")
	// ErrExtendedStoreRequired indicates the store does not support mixed actions.
	ErrExtendedStoreRequired = errors.New("durable: store does not support mixed transactions")
)

// WriteOptions includes caller-owned rows in the same transaction.
// Token is optional for staging. Create and ApplyOnce detect retries using durable markers.
type WriteOptions struct {
	Token      string
	Additional []table.Action
}

// CreateResult distinguishes a committed creation from an identical replay.
type CreateResult struct{ AlreadyExists bool }

// ConditionFailure identifies the row whose precondition failed.
type ConditionFailure struct {
	Row             string
	AdditionalIndex int
}

// WriteError contains condition failures with durable row names.
// An empty list means the service did not identify a failed row.
type WriteError struct {
	Failures []ConditionFailure
	cause    error
}

func (e *WriteError) Error() string {
	return fmt.Sprintf("durable: transaction conditions failed: %v", e.Failures)
}

// Unwrap returns the underlying table error.
func (e *WriteError) Unwrap() error { return e.cause }

type actionStore interface {
	Transact(context.Context, string, ...table.Action) error
}

func (c *Client) write(ctx context.Context, opts WriteOptions, own []table.Action, rows ...string) error {
	store, ok := c.store.(actionStore)
	if !ok {
		return ErrExtendedStoreRequired
	}
	if len(opts.Additional) > 100-len(own) {
		return table.ErrTransactionLimit
	}
	for _, a := range opts.Additional {
		pk, pkOK := a.Key.PK.(string)
		sk, skOK := a.Key.SK.(string)
		if !pkOK || !skOK || pk == "" || sk == "" {
			return &table.ConfigError{Field: "Additional", Reason: "requires nonempty string keys"}
		}
		if sk == "state" || sk == creationKey || strings.HasPrefix(sk, "outbox#") || strings.HasPrefix(sk, "inbox#") {
			return ErrReservedKey
		}
	}
	actions := append(append([]table.Action(nil), own...), opts.Additional...)
	err := store.Transact(ctx, opts.Token, actions...)
	if !errors.Is(err, table.ErrConditionFailed) {
		return err
	}
	failure := &WriteError{cause: err}
	var tx *table.TransactionError
	if errors.As(err, &tx) {
		for _, i := range tx.FailedActions {
			if i < 0 || i >= len(actions) {
				continue
			}
			if i < len(rows) {
				failure.Failures = append(failure.Failures, ConditionFailure{Row: rows[i], AdditionalIndex: -1})
			} else {
				failure.Failures = append(failure.Failures, ConditionFailure{Row: "additional", AdditionalIndex: i - len(rows)})
			}
		}
	}
	return failure
}

func failedRow(err error, row string) bool {
	var failure *WriteError
	if !errors.As(err, &failure) {
		return false
	}
	if len(failure.Failures) == 0 {
		return true
	}
	for _, item := range failure.Failures {
		if item.Row == row {
			return true
		}
	}
	return false
}

func recordAction(row Record, cond table.Condition) table.Action {
	attrs := map[string]any{}
	if row.Version != 0 {
		attrs["Version"] = row.Version
	}
	if row.Body != nil {
		attrs["Body"] = row.Body
	}
	if row.Fingerprint != nil {
		attrs["Fingerprint"] = row.Fingerprint
	}
	return table.Action{Key: table.Key{PK: row.PK, SK: row.SK}, Put: attrs, Condition: cond}
}

// Create reserves state at version one and atomically creates any additional rows.
func (c *Client) Create(ctx context.Context, aggregate string, state json.RawMessage, opts WriteOptions) (CreateResult, error) {
	var result CreateResult
	if len(opts.Additional) > 98 {
		return result, table.ErrTransactionLimit
	}
	update, err := stateWrite(aggregate, state, 0)
	if err != nil {
		return result, err
	}
	// Encode bytes explicitly so a valid RawMessage is compared byte-for-byte.
	input, err := json.Marshal(struct {
		State      []byte
		Additional []table.Action
	}{state, opts.Additional})
	if err != nil {
		return result, err
	}
	hash := sha256.Sum256(input)
	marker := Record{PK: aggregate, SK: creationKey, Fingerprint: hash[:]}
	opts.Token = ""
	err = c.write(ctx, opts, []table.Action{recordAction(*update.Put, update.Condition), recordAction(marker, table.Condition{Attribute: "PK", Absent: true})}, "state", "creation")
	if err == nil || (!failedRow(err, "state") && !failedRow(err, "creation")) {
		return result, err
	}
	found, readErr := c.store.Get(ctx, table.Key{PK: aggregate, SK: creationKey})
	if readErr == nil {
		if bytes.Equal(found.Fingerprint, hash[:]) {
			return CreateResult{AlreadyExists: true}, nil
		}
		return result, ErrCreateConflict
	}
	if !errors.Is(readErr, table.ErrNotFound) {
		return result, errors.Join(err, readErr)
	}
	current, version, readErr := c.State(ctx, aggregate)
	if readErr != nil {
		return result, errors.Join(err, readErr)
	}
	if version == 1 && len(opts.Additional) == 0 && bytes.Equal(current, state) {
		return CreateResult{AlreadyExists: true}, nil
	}
	return result, ErrCreateConflict
}

// StageWithOptions commits state, outbox and application writes atomically.
func (c *Client) StageWithOptions(ctx context.Context, aggregate string, state json.RawMessage, expected int64, event outbox.Event, opts WriteOptions) error {
	update, row, err := stageWrites(aggregate, state, expected, event)
	if err != nil {
		return err
	}
	return c.write(ctx, opts, []table.Action{recordAction(*update.Put, update.Condition), recordAction(*row.Put, row.Condition)}, "state", "outbox")
}

// ApplyOnceWithOptions commits state, inbox and application writes atomically.
func (c *Client) ApplyOnceWithOptions(ctx context.Context, aggregate, consumer, eventID string, body []byte, state json.RawMessage, expected int64, opts WriteOptions) (bool, error) {
	update, row, err := inboxWrites(aggregate, consumer, eventID, body, state, expected)
	if err != nil {
		return false, err
	}
	opts.Token = ""
	err = c.write(ctx, opts, []table.Action{recordAction(*update.Put, update.Condition), recordAction(*row.Put, row.Condition)}, "state", "inbox")
	if err == nil {
		return true, nil
	}
	if !failedRow(err, "inbox") {
		return false, err
	}
	return c.replay(ctx, *row.Put, err)
}
