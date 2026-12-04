// Package durable composes DynamoDB transactions for state, outbox and inbox records.
package durable

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/outbox"
)

// ErrEventConflict indicates that an event identity was reused with a different payload.
var ErrEventConflict = errors.New("durable: event identity conflict")

// Record is the single-table schema. The application supplies a table with PK and SK.
type Record struct {
	PK          string `dynamo:"pk"`
	SK          string `dynamo:"sk"`
	Version     int64
	Body        []byte
	Fingerprint []byte
}

// Store is implemented by table.Client[Record].
type Store interface {
	Get(context.Context, table.Key) (Record, error)
	QueryPage(context.Context, any, table.PageOptions) (table.Page[Record], error)
	TransactionConditional(context.Context, string, ...table.ConditionalWrite[Record]) error
}

// Client binds durable operations to a caller-owned DynamoDB table.
type Client struct{ store Store }

// New borrows a typed table.
func New(store Store) (*Client, error) {
	if store == nil {
		return nil, errors.New("durable: a table is required")
	}
	return &Client{store}, nil
}

func validID(id string) bool { return len(id) > 0 && len(id) <= 256 && utf8.ValidString(id) }

func stateWrite(pk string, state json.RawMessage, expected int64) (table.ConditionalWrite[Record], error) {
	if !validID(pk) || expected < 0 || expected == int64(^uint64(0)>>1) || len(state) > 300<<10 || !json.Valid(state) {
		return table.ConditionalWrite[Record]{}, errors.New("durable: invalid state, key or expected version")
	}
	condition := table.Condition{Attribute: "Version", Equals: expected}
	if expected == 0 {
		condition = table.Condition{Attribute: "PK", Absent: true}
	}
	record := Record{PK: pk, SK: "state", Version: expected + 1, Body: state}
	return table.ConditionalWrite[Record]{Write: table.Write[Record]{Put: &record}, Condition: condition}, nil
}

// Stage atomically updates the aggregate and records the event for later publication.
func (c *Client) Stage(ctx context.Context, aggregate string, state json.RawMessage, expected int64, event outbox.Event, token string) error {
	update, row, err := stageWrites(aggregate, state, expected, event)
	if err != nil {
		return err
	}
	return c.store.TransactionConditional(ctx, token, update, row)
}

func stageWrites(aggregate string, state json.RawMessage, expected int64, event outbox.Event) (table.ConditionalWrite[Record], table.ConditionalWrite[Record], error) {
	update, err := stateWrite(aggregate, state, expected)
	if err != nil {
		return update, table.ConditionalWrite[Record]{}, err
	}
	if err := event.Validate(200 << 10); err != nil {
		return update, table.ConditionalWrite[Record]{}, err
	}
	if !validID(event.ID) {
		return update, table.ConditionalWrite[Record]{}, outbox.ErrInvalidEvent
	}
	body, err := json.Marshal(event)
	if err != nil {
		return update, table.ConditionalWrite[Record]{}, err
	}
	row := Record{PK: aggregate, SK: "outbox#" + event.ID, Body: body}
	return update, table.ConditionalWrite[Record]{Write: table.Write[Record]{Put: &row}, Condition: table.Condition{Attribute: "PK", Absent: true}}, nil
}

// DispatchPage publishes pending events for one aggregate. The cursor advances
// only after acknowledging the page. Callers must deduplicate by event ID.
func (c *Client) DispatchPage(ctx context.Context, aggregate, cursor string, limit int, publisher outbox.Publisher) (string, error) {
	if !validID(aggregate) || limit < 1 || limit > 100 || publisher == nil {
		return "", errors.New("durable: invalid dispatch configuration")
	}
	page, err := c.store.QueryPage(ctx, aggregate, table.PageOptions{QueryOptions: table.QueryOptions{SortPrefix: "outbox#", PageSize: limit}, Cursor: cursor})
	if err != nil {
		return "", err
	}
	for _, row := range page.Items {
		var event outbox.Event
		if row.PK != aggregate || !strings.HasPrefix(row.SK, "outbox#") || json.Unmarshal(row.Body, &event) != nil || row.SK != "outbox#"+event.ID || event.Validate(200<<10) != nil {
			return "", errors.New("durable: invalid pending record")
		}
		if err := publisher.Publish(ctx, event); err != nil {
			return "", err
		}
		key := table.Key{PK: aggregate, SK: row.SK}
		if err := c.store.TransactionConditional(ctx, "", table.ConditionalWrite[Record]{Write: table.Write[Record]{Delete: &key}}); err != nil {
			return "", err
		}
	}
	return page.Next, nil
}

// ApplyOnce records the delivery and changes state in a single transaction.
// A replay returns false and checks that the payload matches the original.
func (c *Client) ApplyOnce(ctx context.Context, aggregate, consumer, eventID string, body []byte, state json.RawMessage, expected int64) (bool, error) {
	update, row, err := inboxWrites(aggregate, consumer, eventID, body, state, expected)
	if err != nil {
		return false, err
	}
	err = c.store.TransactionConditional(ctx, "", update, row)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, table.ErrConditionFailed) {
		return false, err
	}
	return c.replay(ctx, *row.Put, err)
}

func inboxWrites(aggregate, consumer, eventID string, body []byte, state json.RawMessage, expected int64) (table.ConditionalWrite[Record], table.ConditionalWrite[Record], error) {
	if !validID(consumer) || !validID(eventID) {
		return table.ConditionalWrite[Record]{}, table.ConditionalWrite[Record]{}, errors.New("durable: invalid consumer or event ID")
	}
	update, err := stateWrite(aggregate, state, expected)
	if err != nil {
		return update, table.ConditionalWrite[Record]{}, err
	}
	identity, _ := json.Marshal([2]string{consumer, eventID})
	identityDigest := sha256.Sum256(identity)
	digest := sha256.Sum256(body)
	key := "inbox#" + hex.EncodeToString(identityDigest[:])
	row := Record{PK: aggregate, SK: key, Fingerprint: digest[:]}
	return update, table.ConditionalWrite[Record]{Write: table.Write[Record]{Put: &row}, Condition: table.Condition{Attribute: "PK", Absent: true}}, nil
}

func (c *Client) replay(ctx context.Context, row Record, cause error) (bool, error) {
	previous, err := c.store.Get(ctx, table.Key{PK: row.PK, SK: row.SK})
	if err != nil {
		return false, errors.Join(cause, err)
	}
	if !bytes.Equal(previous.Fingerprint, row.Fingerprint) {
		return false, ErrEventConflict
	}
	return false, nil
}

// State reads the current aggregate state and its optimistic version.
func (c *Client) State(ctx context.Context, aggregate string) (json.RawMessage, int64, error) {
	if !validID(aggregate) {
		return nil, 0, errors.New("durable: invalid aggregate ID")
	}
	row, err := c.store.Get(ctx, table.Key{PK: aggregate, SK: "state"})
	if err != nil {
		return nil, 0, err
	}
	return row.Body, row.Version, nil
}
