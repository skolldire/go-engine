// Package kinesis publishes and consumes typed JSON on Amazon Kinesis Data Streams.
package kinesis

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/kinesis"
	"github.com/aws/aws-sdk-go-v2/service/kinesis/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidRecord indicates that a stream record could not be decoded.
var ErrInvalidRecord = errors.New("aws/kinesis: invalid JSON record")

// ConfigError describes invalid client or operation arguments.
type ConfigError = core.ConfigError

// Config selects a stream by name and a per-shard polling interval.
type Config struct {
	Name         string        `mapstructure:"name"`
	PollInterval time.Duration `mapstructure:"poll_interval"`
}

// DefaultConfig sets a polling interval of 250 milliseconds.
func DefaultConfig() Config { return Config{PollInterval: 250 * time.Millisecond} }

var streamName = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,128}$`)

// Validate checks the stream settings.
func (cfg Config) Validate() error {
	if !streamName.MatchString(cfg.Name) {
		return &ConfigError{Field: "name", Reason: "must be a valid stream name"}
	}
	if cfg.PollInterval != 0 && cfg.PollInterval < 200*time.Millisecond {
		return &ConfigError{Field: "poll_interval", Reason: "must be at least 200ms"}
	}
	return nil
}

// Dependencies supplies optional message context propagation.
type Dependencies struct {
	InjectHeaders  func(context.Context, map[string]string) map[string]string
	ExtractHeaders func(context.Context, map[string]string) context.Context
}

// Client uses the caller's AWS session for one named stream.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	deps    Dependencies
}

// New configures a stream without making network requests.
func New(session *core.Session, cfg Config) (*Client, error) {
	return NewWithDependencies(session, cfg, Dependencies{})
}

// NewWithDependencies configures a stream with optional propagation hooks.
func NewWithDependencies(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = DefaultConfig().PollInterval
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg, deps: deps}, nil
}

// Raw exposes the SDK client for advanced operations, including provisioning.
func (c *Client) Raw() *sdk.Client { return c.native }

// Position identifies a record within its shard.
type Position struct{ Shard, Sequence string }

// Record is a typed message along with its partition key and position.
type Record[T any] struct {
	Key      string
	Position Position
	Value    T
	Headers  map[string]string
}

// PublishJSON writes one record. Supply the previous position for the same key
// when the producer requires strictly increasing sequence numbers.
func PublishJSON[T any](ctx context.Context, c *Client, key string, value T, after ...Position) (Position, error) {
	if !utf8.ValidString(key) || utf8.RuneCountInString(key) > 256 || key == "" {
		return Position{}, &ConfigError{Field: "key", Reason: "must contain 1 to 256 UTF-8 characters"}
	}
	if len(after) > 1 || (len(after) == 1 && after[0].Sequence == "") {
		return Position{}, &ConfigError{Field: "after", Reason: "requires at most one previous record with a sequence"}
	}
	payload, err := json.Marshal(value)
	if err != nil || bytes.Equal(payload, []byte("null")) {
		return Position{}, &ConfigError{Field: "value", Reason: "must encode to non-null JSON and fit in 1 MiB with the key"}
	}
	if c.deps.InjectHeaders != nil && ctx != nil {
		payload, err = encodeRecord(payload, c.deps.InjectHeaders(ctx, make(map[string]string)))
		if err != nil {
			return Position{}, err
		}
	}
	if len(payload)+len(key) > 1<<20 {
		return Position{}, &ConfigError{Field: "value", Reason: "record and partition key must fit in 1 MiB"}
	}
	input := &sdk.PutRecordInput{StreamName: aws.String(c.cfg.Name), PartitionKey: aws.String(key), Data: payload}
	if len(after) == 1 {
		input.SequenceNumberForOrdering = aws.String(after[0].Sequence)
	}
	result, err := core.Call(ctx, c.session, nil, "put record", c.cfg.Name, func(ctx context.Context) (*sdk.PutRecordOutput, error) {
		return c.native.PutRecord(ctx, input)
	})
	if err != nil {
		return Position{}, err
	}
	return Position{Shard: aws.ToString(result.ShardId), Sequence: aws.ToString(result.SequenceNumber)}, nil
}

// CheckpointStore persists the last successful sequence for each stream and
// shard. Load returns an empty sequence when the consumer has no checkpoint.
type CheckpointStore interface {
	Load(ctx context.Context, stream, shard string) (string, error)
	Save(ctx context.Context, stream, shard, sequence string) error
}

type cursor struct{ shard, sequence, iterator string }

// Consume starts from the oldest retained record in each shard, or after the
// sequence in checkpoints. A nil store allows a fresh replay on each call.
// The handler runs serially, and errors stop consumption before the next
// record. The caller owns the context and any durable checkpoint store.
// This consumer discovers the shard topology at startup.
func Consume[T any](ctx context.Context, c *Client, checkpoints CheckpointStore, handle func(context.Context, Record[T]) error) error {
	if ctx == nil || handle == nil {
		return &ConfigError{Field: "consume", Reason: "context and handler are required"}
	}
	cursors, err := c.cursors(ctx, checkpoints)
	if err != nil {
		return err
	}
	for len(cursors) > 0 {
		for i := range cursors {
			state := &cursors[i]
			if err := ctx.Err(); err != nil {
				return err
			}
			batch, err := core.CallRead(ctx, c.session, nil, "get records", c.cfg.Name, func(ctx context.Context) (*sdk.GetRecordsOutput, error) {
				return c.native.GetRecords(ctx, &sdk.GetRecordsInput{ShardIterator: aws.String(state.iterator), Limit: aws.Int32(100)})
			})
			var expired *types.ExpiredIteratorException
			if errors.As(err, &expired) {
				if err := c.openCursor(ctx, state); err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			for _, item := range batch.Records {
				if err := ctx.Err(); err != nil {
					return err
				}
				position := Position{Shard: state.shard, Sequence: aws.ToString(item.SequenceNumber)}
				record, err := DecodeRecord[T](item.Data, aws.ToString(item.PartitionKey), position)
				if err != nil {
					return err
				}
				handlerCtx := ctx
				if c.deps.ExtractHeaders != nil && len(record.Headers) > 0 {
					handlerCtx = c.deps.ExtractHeaders(ctx, record.Headers)
				}
				if err := handle(handlerCtx, record); err != nil {
					return err
				}
				if checkpoints != nil {
					if err := checkpoints.Save(ctx, c.cfg.Name, state.shard, position.Sequence); err != nil {
						return err
					}
				}
				state.sequence = position.Sequence
			}
			state.iterator = aws.ToString(batch.NextShardIterator)
		}
		active := cursors[:0]
		for _, state := range cursors {
			if state.iterator != "" {
				active = append(active, state)
			}
		}
		cursors = active
		if len(cursors) == 0 {
			break
		}
		timer := time.NewTimer(c.cfg.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}

func (c *Client) cursors(ctx context.Context, checkpoints CheckpointStore) ([]cursor, error) {
	input := &sdk.ListShardsInput{StreamName: aws.String(c.cfg.Name)}
	var cursors []cursor
	for {
		page, err := core.CallRead(ctx, c.session, nil, "list shards", c.cfg.Name, func(ctx context.Context) (*sdk.ListShardsOutput, error) {
			return c.native.ListShards(ctx, input)
		})
		if err != nil {
			return nil, err
		}
		for _, shard := range page.Shards {
			state := cursor{shard: aws.ToString(shard.ShardId)}
			if checkpoints != nil {
				state.sequence, err = checkpoints.Load(ctx, c.cfg.Name, state.shard)
				if err != nil {
					return nil, err
				}
			}
			if err := c.openCursor(ctx, &state); err != nil {
				return nil, err
			}
			cursors = append(cursors, state)
		}
		if aws.ToString(page.NextToken) == "" {
			return cursors, nil
		}
		input = &sdk.ListShardsInput{NextToken: page.NextToken}
	}
}

func (c *Client) openCursor(ctx context.Context, state *cursor) error {
	input := &sdk.GetShardIteratorInput{StreamName: aws.String(c.cfg.Name), ShardId: aws.String(state.shard), ShardIteratorType: types.ShardIteratorTypeTrimHorizon}
	if state.sequence != "" {
		input.ShardIteratorType = types.ShardIteratorTypeAfterSequenceNumber
		input.StartingSequenceNumber = aws.String(state.sequence)
	}
	result, err := core.CallRead(ctx, c.session, nil, "get shard iterator", c.cfg.Name, func(ctx context.Context) (*sdk.GetShardIteratorOutput, error) {
		return c.native.GetShardIterator(ctx, input)
	})
	if err != nil {
		return err
	}
	state.iterator = aws.ToString(result.ShardIterator)
	return nil
}

// DecodeRecord decodes a record published by PublishJSON.
func DecodeRecord[T any](payload []byte, key string, position Position) (Record[T], error) {
	record := Record[T]{Key: key, Position: position}
	body, headers, err := splitRecord(payload)
	if err != nil || bytes.Equal(bytes.TrimSpace(body), []byte("null")) || json.Unmarshal(body, &record.Value) != nil {
		return Record[T]{}, fmt.Errorf("%w at shard %s, sequence %s", ErrInvalidRecord, position.Shard, position.Sequence)
	}
	record.Headers = headers
	return record, nil
}
