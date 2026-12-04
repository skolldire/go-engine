package lambdaevents

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/aws/kinesis"
)

func shardFromEventID(id string) string {
	shard, _, ok := strings.Cut(id, ":")
	if !ok {
		return ""
	}
	return shard
}

// Kinesis returns a Lambda handler that reports the first failed sequence.
func Kinesis[T any](handler func(context.Context, kinesis.Record[T]) error, c Config) func(context.Context, events.KinesisEvent) (events.KinesisEventResponse, error) {
	var seen atomic.Bool
	return func(ctx context.Context, event events.KinesisEvent) (events.KinesisEventResponse, error) {
		response := events.KinesisEventResponse{BatchItemFailures: []events.KinesisBatchItemFailure{}}
		if err := c.validate(); err != nil {
			return response, err
		}
		if handler == nil {
			return response, invalid("Kinesis handler")
		}
		for _, record := range event.Records {
			if record.EventSource != "aws:kinesis" || record.Kinesis.SequenceNumber == "" || record.EventID == "" {
				return response, invalid("Kinesis")
			}
		}
		ctx, finish := c.invocation(ctx, "kinesis", &seen, "pubsub")
		defer finish()
		for _, record := range event.Records {
			pos := kinesis.Position{Shard: shardFromEventID(record.EventID), Sequence: record.Kinesis.SequenceNumber}
			item, err := kinesis.DecodeRecord[T](record.Kinesis.Data, record.Kinesis.PartitionKey, pos)
			delivery := Delivery{Source: "kinesis", ARN: record.EventSourceArn, ID: record.EventID, Body: record.Kinesis.Data, Headers: item.Headers}
			if process(ctx, c, delivery, item, err, handler) != nil {
				response.BatchItemFailures = append(response.BatchItemFailures, events.KinesisBatchItemFailure{ItemIdentifier: pos.Sequence})
				break
			}
		}
		return response, nil
	}
}

// DynamoDBStream returns a Lambda handler that reports the first failed sequence.
func DynamoDBStream[T any](handler func(context.Context, dynamodbstreams.Change[T]) error, c Config) func(context.Context, events.DynamoDBEvent) (events.DynamoDBEventResponse, error) {
	var seen atomic.Bool
	return func(ctx context.Context, event events.DynamoDBEvent) (events.DynamoDBEventResponse, error) {
		response := events.DynamoDBEventResponse{BatchItemFailures: []events.DynamoDBBatchItemFailure{}}
		if err := c.validate(); err != nil {
			return response, err
		}
		if handler == nil {
			return response, invalid("DynamoDB Streams handler")
		}
		for _, record := range event.Records {
			if record.EventSource != "aws:dynamodb" || record.Change.SequenceNumber == "" || record.EventID == "" {
				return response, invalid("DynamoDB Streams")
			}
		}
		ctx, finish := c.invocation(ctx, "dynamodb", &seen, "datasource")
		defer finish()
		for _, record := range event.Records {
			wire, err := json.Marshal(record)
			var item dynamodbstreams.Change[T]
			if err == nil {
				item, err = dynamodbstreams.DecodeEvent[T](wire)
			}
			delivery := Delivery{Source: "dynamodb", ARN: record.EventSourceArn, ID: record.EventID, Body: wire}
			if process(ctx, c, delivery, item, err, handler) != nil {
				response.BatchItemFailures = append(response.BatchItemFailures, events.DynamoDBBatchItemFailure{ItemIdentifier: record.Change.SequenceNumber})
				break
			}
		}
		return response, nil
	}
}
