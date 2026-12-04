package lambdatest

import (
	"encoding/json"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
)

// Kinesis builds one shard's batch with deterministic sequence numbers starting at one.
func Kinesis[T any](arn, shard, partitionKey string, values ...T) (events.KinesisEvent, error) {
	var event events.KinesisEvent
	for i, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			return events.KinesisEvent{}, err
		}
		sequence := strconv.Itoa(i + 1)
		event.Records = append(event.Records, events.KinesisEventRecord{
			EventSource: "aws:kinesis", EventSourceArn: arn, EventID: shard + ":" + sequence, EventName: "aws:kinesis:record", EventVersion: "1.0",
			Kinesis: events.KinesisRecord{Data: data, PartitionKey: partitionKey, SequenceNumber: sequence, KinesisSchemaVersion: "1.0"},
		})
	}
	return event, nil
}

// DynamoDBRecord specifies the operation and DynamoDB attribute images for a fixture.
type DynamoDBRecord struct {
	Operation                dynamodbstreams.Operation
	Keys, OldImage, NewImage map[string]events.DynamoDBAttributeValue
}

// DynamoDBStream builds a batch with deterministic event IDs and sequence numbers.
func DynamoDBStream(arn string, records ...DynamoDBRecord) events.DynamoDBEvent {
	var event events.DynamoDBEvent
	for i, record := range records {
		sequence := strconv.Itoa(i + 1)
		event.Records = append(event.Records, events.DynamoDBEventRecord{
			EventSource: "aws:dynamodb", EventSourceArn: arn, EventID: "event-" + sequence, EventName: string(record.Operation), EventVersion: "1.1",
			Change: events.DynamoDBStreamRecord{SequenceNumber: sequence, Keys: record.Keys, OldImage: record.OldImage, NewImage: record.NewImage},
		})
	}
	return event
}

// KinesisCheckpoints returns sequence numbers reported as failed, in response order.
func KinesisCheckpoints(response events.KinesisEventResponse) []string {
	sequences := make([]string, len(response.BatchItemFailures))
	for i, failure := range response.BatchItemFailures {
		sequences[i] = failure.ItemIdentifier
	}
	return sequences
}

// DynamoDBCheckpoints returns sequence numbers reported as failed, in response order.
func DynamoDBCheckpoints(response events.DynamoDBEventResponse) []string {
	sequences := make([]string, len(response.BatchItemFailures))
	for i, failure := range response.BatchItemFailures {
		sequences[i] = failure.ItemIdentifier
	}
	return sequences
}
