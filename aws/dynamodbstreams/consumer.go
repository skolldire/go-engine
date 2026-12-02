package dynamodbstreams

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	sdk "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
	"github.com/skolldire/go-engine/aws/core"
)

type cursor struct {
	shard, parent, sequence, iterator string
	opened, finished                  bool
}

const discoveryInterval = 5 * time.Second

// Consume reads retained changes in shard order until the context ends or an
// operation fails. It drains known parent shards before their children and
// checkpoints a record only after the handler succeeds. A nil store replays
// retained records on each call.
func Consume[T any](ctx context.Context, c *Client, store CheckpointStore, handle func(context.Context, Change[T]) error) error {
	if ctx == nil || handle == nil {
		return &ConfigError{Field: "consume", Reason: "context and handler are required"}
	}
	arn, err := c.resolve(ctx)
	if err != nil {
		return err
	}
	cursors := make(map[string]*cursor)
	var ordered []*cursor
	var nextDiscovery time.Time
	for ctx.Err() == nil {
		if !time.Now().Before(nextDiscovery) {
			ordered, err = c.discover(ctx, arn, cursors)
			if err != nil {
				return err
			}
			nextDiscovery = time.Now().Add(discoveryInterval)
		}
		for _, state := range ordered {
			parent := cursors[state.parent]
			if state.finished || (parent != nil && !parent.finished) {
				continue
			}
			if !state.opened {
				if store != nil {
					state.sequence, err = store.Load(ctx, arn, state.shard)
					if err != nil {
						return err
					}
				}
				if err := c.open(ctx, arn, state); err != nil {
					return err
				}
				if state.finished {
					continue
				}
			}
			batch, err := core.CallRead(ctx, c.session, nil, "get stream records", c.cfg.Table, func(ctx context.Context) (*sdk.GetRecordsOutput, error) {
				return c.native.GetRecords(ctx, &sdk.GetRecordsInput{ShardIterator: aws.String(state.iterator), Limit: aws.Int32(100)})
			})
			var expired *types.ExpiredIteratorException
			if errors.As(err, &expired) {
				if err := c.open(ctx, arn, state); err != nil {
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
				change, err := decode[T](state.shard, item)
				if err != nil {
					return err
				}
				if err := handle(ctx, change); err != nil {
					return err
				}
				if store != nil {
					if err := store.Save(ctx, arn, state.shard, change.Sequence); err != nil {
						return err
					}
				}
				state.sequence = change.Sequence
			}
			state.iterator = aws.ToString(batch.NextShardIterator)
			state.finished = state.iterator == ""
		}
		timer := time.NewTimer(c.cfg.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return ctx.Err()
}

func (c *Client) resolve(ctx context.Context) (string, error) {
	output, err := core.CallRead(ctx, c.session, nil, "resolve table stream", c.cfg.Table, func(ctx context.Context) (*dynamodb.DescribeTableOutput, error) {
		return c.dynamo.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(c.cfg.Table)})
	})
	if err != nil {
		return "", err
	}
	if output.Table == nil || aws.ToString(output.Table.LatestStreamArn) == "" ||
		(output.Table.StreamSpecification != nil && !aws.ToBool(output.Table.StreamSpecification.StreamEnabled)) {
		return "", ErrStreamDisabled
	}
	return aws.ToString(output.Table.LatestStreamArn), nil
}

func (c *Client) discover(ctx context.Context, arn string, cursors map[string]*cursor) ([]*cursor, error) {
	input := &sdk.DescribeStreamInput{StreamArn: aws.String(arn)}
	var ordered []*cursor
	seen := make(map[string]bool)
	for {
		page, err := core.CallRead(ctx, c.session, nil, "describe table stream", c.cfg.Table, func(ctx context.Context) (*sdk.DescribeStreamOutput, error) {
			return c.native.DescribeStream(ctx, input)
		})
		if err != nil {
			return nil, err
		}
		if page.StreamDescription == nil {
			return nil, ErrInvalidRecord
		}
		for _, shard := range page.StreamDescription.Shards {
			id := aws.ToString(shard.ShardId)
			if id == "" || seen[id] {
				return nil, ErrInvalidRecord
			}
			seen[id] = true
			state := cursors[id]
			if state == nil {
				state = &cursor{shard: id, parent: aws.ToString(shard.ParentShardId)}
				cursors[id] = state
			}
			ordered = append(ordered, state)
		}
		input.ExclusiveStartShardId = page.StreamDescription.LastEvaluatedShardId
		if aws.ToString(input.ExclusiveStartShardId) == "" {
			break
		}
	}
	for id := range cursors {
		if !seen[id] {
			delete(cursors, id)
		}
	}
	return ordered, nil
}

func (c *Client) open(ctx context.Context, arn string, state *cursor) error {
	input := &sdk.GetShardIteratorInput{
		StreamArn: aws.String(arn), ShardId: aws.String(state.shard), ShardIteratorType: types.ShardIteratorTypeTrimHorizon,
	}
	if state.sequence != "" {
		input.ShardIteratorType = types.ShardIteratorTypeAfterSequenceNumber
		input.SequenceNumber = aws.String(state.sequence)
	}
	out, err := core.CallRead(ctx, c.session, nil, "get stream shard iterator", c.cfg.Table, func(ctx context.Context) (*sdk.GetShardIteratorOutput, error) {
		return c.native.GetShardIterator(ctx, input)
	})
	if err != nil {
		return err
	}
	state.iterator = aws.ToString(out.ShardIterator)
	state.opened = true
	state.finished = state.iterator == ""
	return nil
}
