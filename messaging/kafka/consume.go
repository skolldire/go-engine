package kafka

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"

	wire "github.com/segmentio/kafka-go"
)

// Subscribe processes partitions in parallel and processes one record at a time
// per partition. A terminal record or commit failure ends the subscription.
// A new subscription resumes from broker-committed offsets.
func (c *Client) Subscribe(ctx context.Context, handler Handler) error {
	if ctx == nil || handler == nil || c.cfg.GroupID == "" {
		return ErrInvalidInput
	}
	if ctx.Err() != nil {
		return nil
	}
	group, err := wire.NewConsumerGroup(wire.ConsumerGroupConfig{
		ID: c.cfg.GroupID, Brokers: c.cfg.Brokers, Topics: []string{c.cfg.Topic},
		Dialer: c.dialer, Timeout: c.cfg.Timeout, RebalanceTimeout: c.cfg.Timeout,
	})
	if err != nil {
		return err
	}

	run, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var workers sync.WaitGroup
	defer func() {
		_ = group.Close()
		workers.Wait()
	}()

	for {
		generation, err := group.Next(run)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if cause := context.Cause(run); cause != nil {
				return cause
			}
			return err
		}
		for _, assignment := range generation.Assignments[c.cfg.Topic] {
			workers.Add(1)
			generation.Start(func(generationCtx context.Context) {
				defer workers.Done()
				partitionCtx, stop := context.WithCancelCause(run)
				defer stop(nil)
				unlink := context.AfterFunc(generationCtx, func() { stop(wire.ErrGenerationEnded) })
				defer unlink()
				if generationCtx.Err() != nil || partitionCtx.Err() != nil {
					return
				}
				err := c.runPartition(partitionCtx, generation, assignment, handler)
				if err != nil && partitionCtx.Err() == nil {
					cancel(fmt.Errorf("kafka partition %d: %w", assignment.ID, err))
				}
			})
		}
	}
}

func (c *Client) runPartition(ctx context.Context, gen *wire.Generation, assignment wire.PartitionAssignment, handler Handler) error {
	reader := wire.NewReader(wire.ReaderConfig{
		Brokers: c.cfg.Brokers, Topic: c.cfg.Topic, Partition: assignment.ID,
		Dialer: c.dialer, QueueCapacity: 1, MaxWait: c.cfg.Timeout,
		OffsetOutOfRangeError: true,
	})
	defer func() { _ = reader.Close() }()
	if err := reader.SetOffset(assignment.Offset); err != nil {
		return err
	}

	var park func(context.Context, wire.Message) error
	if c.cfg.DLQTopic != "" {
		park = c.park
	}
	if c.deps.ExtractHeaders != nil {
		next := handler
		handler = func(ctx context.Context, msg Message) error {
			return next(c.deps.ExtractHeaders(ctx, msg.Headers), msg)
		}
	}
	return consumePartition(ctx, reader.FetchMessage, handler, park, func(ctx context.Context, msg wire.Message) error {
		request := &wire.OffsetCommitRequest{
			GroupID: gen.GroupID, GenerationID: int(gen.ID), MemberID: gen.MemberID,
			Topics: map[string][]wire.OffsetCommit{msg.Topic: {{Partition: msg.Partition, Offset: msg.Offset + 1}}},
		}
		client := wire.Client{Addr: c.writer.Addr, Transport: c.transport, Timeout: c.cfg.Timeout}
		response, err := client.OffsetCommit(ctx, request)
		if err != nil {
			return err
		}
		for _, partition := range response.Topics[msg.Topic] {
			if partition.Partition == msg.Partition {
				return partition.Error
			}
		}
		return errors.New("kafka commit response omitted partition")
	})
}

func consumePartition(ctx context.Context, fetch func(context.Context) (wire.Message, error), handler Handler, park func(context.Context, wire.Message) error, commit func(context.Context, wire.Message) error) error {
	for ctx.Err() == nil {
		msg, err := fetch(ctx)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		outcome := handle(ctx, handler, fromWire(msg))
		if err := ctx.Err(); err != nil {
			return err
		}
		if outcome != nil {
			if park == nil {
				return errors.Join(ErrNoDLQ, outcome)
			}
			if err := park(ctx, msg); err != nil {
				return errors.Join(outcome, fmt.Errorf("publish dead letter: %w", err))
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := commit(ctx, msg); err != nil {
			return fmt.Errorf("commit offset: %w", err)
		}
	}
	return ctx.Err()
}

func handle(ctx context.Context, handler Handler, message Message) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrHandlerPanic
		}
	}()
	return handler(ctx, message)
}

func fromWire(msg wire.Message) Message {
	headers := make(map[string]string, len(msg.Headers))
	for _, h := range msg.Headers {
		headers[h.Key] = string(h.Value)
	}
	return Message{Topic: msg.Topic, Key: bytes.Clone(msg.Key), Value: bytes.Clone(msg.Value),
		Headers: headers, Offset: msg.Offset, Partition: msg.Partition, Time: msg.Time}
}

func (c *Client) park(ctx context.Context, msg wire.Message) error {
	dead := fromWire(msg)
	dead.Topic = c.cfg.DLQTopic
	dead.Headers["x-original-topic"] = msg.Topic
	dead.Headers["x-original-partition"] = strconv.Itoa(msg.Partition)
	dead.Headers["x-original-offset"] = strconv.FormatInt(msg.Offset, 10)
	return c.Publish(ctx, dead)
}
