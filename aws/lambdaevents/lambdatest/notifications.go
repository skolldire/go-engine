package lambdatest

import (
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
)

// SNS builds notifications with JSON message bodies and deterministic message IDs.
func SNS[T any](topicARN string, values ...T) (events.SNSEvent, error) {
	var event events.SNSEvent
	for i, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			return events.SNSEvent{}, err
		}
		event.Records = append(event.Records, events.SNSEventRecord{
			EventSource: "aws:sns", EventVersion: "1.0",
			SNS: events.SNSEntity{Type: "Notification", TopicArn: topicARN, MessageID: strconv.Itoa(i + 1), Message: string(data)},
		})
	}
	return event, nil
}

// EventBridge builds an event with a JSON detail and a caller-supplied identity.
func EventBridge[T any](id, source, detailType string, detail T) (events.CloudWatchEvent, error) {
	data, err := json.Marshal(detail)
	if err != nil {
		return events.CloudWatchEvent{}, err
	}
	return events.CloudWatchEvent{Version: "0", ID: id, Source: source, DetailType: detailType, Detail: data}, nil
}

// S3 builds one ObjectCreated:Put notification per key, encoding keys as S3 does on the wire.
func S3(bucket string, keys ...string) events.S3Event {
	var event events.S3Event
	for i, key := range keys {
		event.Records = append(event.Records, events.S3EventRecord{
			EventSource: "aws:s3", EventVersion: "2.1", EventName: "ObjectCreated:Put",
			S3: events.S3Entity{SchemaVersion: "1.0", Bucket: events.S3Bucket{Name: bucket, Arn: "arn:aws:s3:::" + bucket},
				Object: events.S3Object{Key: url.QueryEscape(key), URLDecodedKey: key, Sequencer: strconv.FormatInt(int64(i+1), 16)}},
		})
	}
	return event
}
