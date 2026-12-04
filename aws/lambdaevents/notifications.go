package lambdaevents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sync/atomic"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/queue"
)

// SNS adapts asynchronous SNS notifications. Returning an error fails the invocation.
func SNS[T any](handler func(context.Context, queue.Message[T]) error, c Config) func(context.Context, events.SNSEvent) error {
	var seen atomic.Bool
	return func(ctx context.Context, event events.SNSEvent) error {
		if err := c.validate(); err != nil {
			return err
		}
		if handler == nil {
			return invalid("SNS handler")
		}
		ctx, finish := c.invocation(ctx, "sns", &seen, "pubsub")
		defer finish()
		var failures error
		for _, record := range event.Records {
			n := record.SNS
			attrs := make(map[string]string)
			for k, value := range n.MessageAttributes {
				if attribute, ok := value.(map[string]any); ok {
					if s, ok := attribute["Value"].(string); ok {
						attrs[k] = s
					}
				}
			}
			body, err := json.Marshal(n)
			if err != nil {
				failures = errors.Join(failures, err)
				continue
			}
			message, err := queue.DecodeJSON[T](queue.Message[[]byte]{ID: n.MessageID, Body: body, Attributes: attrs, ReceiveCount: 1}, queue.SNS)
			failures = errors.Join(failures, process(ctx, c, Delivery{Source: "sns", ARN: n.TopicArn, ID: n.MessageID, Body: body, Headers: attrs}, message, err, handler))
		}
		return failures
	}
}

// EventBridge adapts a single event with a typed detail.
func EventBridge[T any](handler func(context.Context, queue.Message[T]) error, c Config) func(context.Context, events.CloudWatchEvent) error {
	var seen atomic.Bool
	return func(ctx context.Context, event events.CloudWatchEvent) error {
		if err := c.validate(); err != nil {
			return err
		}
		if handler == nil {
			return invalid("EventBridge handler")
		}
		trigger := "pubsub"
		if event.Source == "aws.events" && event.DetailType == "Scheduled Event" {
			trigger = "timer"
		}
		ctx, finish := c.invocation(ctx, "eventbridge", &seen, trigger)
		defer finish()
		body, err := json.Marshal(event)
		if err != nil {
			return err
		}
		message, err := queue.DecodeJSON[T](queue.Message[[]byte]{ID: event.ID, Body: body, ReceiveCount: 1}, queue.EventBridge)
		return process(ctx, c, Delivery{Source: "eventbridge", ARN: event.Source, ID: event.ID, Body: body, Headers: message.Attributes}, message, err, handler)
	}
}

// S3Record identifies an object notification. Key is URL-decoded.
type S3Record struct {
	Bucket, Key, VersionID, ETag, Sequencer, EventName string
	Size                                               int64
}

// S3 adapts every record from an S3 notification.
func S3(handler func(context.Context, S3Record) error, c Config) func(context.Context, events.S3Event) error {
	var seen atomic.Bool
	return func(ctx context.Context, event events.S3Event) error {
		if err := c.validate(); err != nil {
			return err
		}
		if handler == nil || len(event.Records) == 0 {
			return invalid("S3")
		}
		ctx, finish := c.invocation(ctx, "s3", &seen, "datasource")
		defer finish()
		var failures error
		for _, record := range event.Records {
			obj := record.S3.Object
			key, keyErr := url.QueryUnescape(obj.Key)
			notify := S3Record{Bucket: record.S3.Bucket.Name, Key: key, VersionID: obj.VersionID, ETag: obj.ETag, Sequencer: obj.Sequencer, EventName: record.EventName, Size: obj.Size}
			var validation error
			if record.EventSource != "aws:s3" || notify.Bucket == "" || notify.Key == "" || keyErr != nil {
				validation = invalid("S3")
			}
			body, err := json.Marshal(record)
			if err != nil {
				failures = errors.Join(failures, err)
				continue
			}
			id := fmt.Sprintf("%s/%s/%s/%s/%s", notify.Bucket, notify.Key, notify.VersionID, notify.EventName, notify.Sequencer)
			failures = errors.Join(failures, process(ctx, c, Delivery{Source: "s3", ARN: record.S3.Bucket.Arn, ID: id, Body: body}, notify, validation, handler))
		}
		return failures
	}
}
