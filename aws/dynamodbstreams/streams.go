// Package dynamodbstreams consumes typed changes from Amazon DynamoDB Streams.
package dynamodbstreams

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	sdk "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidRecord means a stream record cannot be decoded as the expected Go type.
var ErrInvalidRecord = errors.New("aws/dynamodbstreams: invalid change record")

// ErrStreamDisabled means the table has no enabled stream.
var ErrStreamDisabled = errors.New("aws/dynamodbstreams: table stream is disabled")

// ConfigError describes invalid configuration or input.
type ConfigError = core.ConfigError

// Config selects a table and the delay between polling rounds.
type Config struct {
	Table        string        `mapstructure:"table"`
	PollInterval time.Duration `mapstructure:"poll_interval"`
}

// DefaultConfig sets a polling interval of 250 milliseconds.
func DefaultConfig() Config { return Config{PollInterval: 250 * time.Millisecond} }

var tableName = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,255}$`)

// Validate checks table and polling settings.
func (cfg Config) Validate() error {
	if !tableName.MatchString(cfg.Table) {
		return &ConfigError{Field: "table", Reason: "requires a valid DynamoDB table name"}
	}
	if cfg.PollInterval != 0 && cfg.PollInterval < 250*time.Millisecond {
		return &ConfigError{Field: "poll_interval", Reason: "must be at least 250ms"}
	}
	return nil
}

// Client consumes the current stream of a single table.
type Client struct {
	session *core.Session
	native  *sdk.Client
	dynamo  *dynamodb.Client
	cfg     Config
}

// New configures a client without requesting AWS resources.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = DefaultConfig().PollInterval
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), dynamo: dynamodb.NewFromConfig(session.Raw()), cfg: cfg}, nil
}

// Table returns the DynamoDB source table name.
func (c *Client) Table() string { return c.cfg.Table }

// Raw returns the native DynamoDB Streams client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Operation identifies the change reported by DynamoDB.
type Operation string

const (
	// Insert indicates an item was created.
	Insert Operation = "INSERT"
	// Modify indicates an item was changed.
	Modify Operation = "MODIFY"
	// Remove indicates an item was deleted.
	Remove Operation = "REMOVE"
)

// Change contains the event key and any item images selected by the stream.
// Key contains only the primary key fields. Images omitted by DynamoDB are nil.
type Change[T any] struct {
	ID        string    `json:"event_id"`
	Operation Operation `json:"operation"`
	Shard     string    `json:"shard"`
	Sequence  string    `json:"sequence"`
	Key       T         `json:"key"`
	Old       *T        `json:"old,omitempty"`
	New       *T        `json:"new,omitempty"`
}

// CheckpointStore stores the last successful sequence for one logical consumer.
// Load returns an empty sequence for shards it has never processed.
type CheckpointStore interface {
	Load(ctx context.Context, streamARN, shard string) (string, error)
	Save(ctx context.Context, streamARN, shard, sequence string) error
}

func decode[T any](shard string, record types.Record) (Change[T], error) {
	change := Change[T]{ID: aws.ToString(record.EventID), Operation: Operation(record.EventName), Shard: shard}
	switch change.Operation {
	case Insert, Modify, Remove:
	default:
		return Change[T]{}, ErrInvalidRecord
	}
	data := record.Dynamodb
	if data == nil || change.ID == "" || len(data.Keys) == 0 || aws.ToString(data.SequenceNumber) == "" {
		return Change[T]{}, ErrInvalidRecord
	}
	change.Sequence = aws.ToString(data.SequenceNumber)
	key, err := image[T](data.Keys)
	if err != nil {
		return Change[T]{}, err
	}
	change.Key = *key
	change.Old, err = image[T](data.OldImage)
	if err != nil {
		return Change[T]{}, err
	}
	change.New, err = image[T](data.NewImage)
	if err != nil {
		return Change[T]{}, err
	}
	return change, nil
}

func image[T any](source map[string]types.AttributeValue) (*T, error) {
	if len(source) == 0 {
		return nil, nil
	}
	converted, err := attributevalue.FromDynamoDBStreamsMap(source)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	value := new(T)
	if err := attributevalue.UnmarshalMap(converted, value); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	return value, nil
}
