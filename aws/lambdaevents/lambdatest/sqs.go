// Package lambdatest builds Lambda delivery fixtures.
package lambdatest

import (
	"encoding/json"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
)

// SQS builds an event from typed message bodies.
func SQS[T any](arn string, values ...T) (events.SQSEvent, error) {
	var event events.SQSEvent
	for i, value := range values {
		body, err := json.Marshal(value)
		if err != nil {
			return events.SQSEvent{}, err
		}
		event.Records = append(event.Records, events.SQSMessage{
			EventSource: "aws:sqs", EventSourceARN: arn, MessageId: strconv.Itoa(i + 1), Body: string(body),
			Attributes: map[string]string{"ApproximateReceiveCount": "1"},
		})
	}
	return event, nil
}

// FailedIDs returns message IDs in the order emitted by the handler.
func FailedIDs(response events.SQSEventResponse) []string {
	ids := make([]string, 0, len(response.BatchItemFailures))
	for _, failure := range response.BatchItemFailures {
		ids = append(ids, failure.ItemIdentifier)
	}
	return ids
}
