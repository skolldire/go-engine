package lambdaevents

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/queue"
)

// SQSOptions configures SQS record handling and JSON decoding.
type SQSOptions struct {
	Config
	Envelope queue.Envelope
}

// SQS returns a Lambda handler with partial batch responses.
func SQS[T any](handler func(context.Context, queue.Message[T]) error, opts SQSOptions) func(context.Context, events.SQSEvent) (events.SQSEventResponse, error) {
	var seen atomic.Bool
	return func(ctx context.Context, event events.SQSEvent) (events.SQSEventResponse, error) {
		response := events.SQSEventResponse{BatchItemFailures: []events.SQSBatchItemFailure{}}
		if err := opts.validate(); err != nil {
			return response, err
		}
		if err := opts.Envelope.Validate(); err != nil {
			return response, err
		}
		if handler == nil {
			return response, invalid("SQS handler")
		}
		groups := make(map[string][]int)
		for i, record := range event.Records {
			if strings.TrimSpace(record.MessageId) == "" {
				return response, fmt.Errorf("SQS record at index %d is missing MessageId", i)
			}
			key := strconv.Itoa(i)
			if group := record.Attributes["MessageGroupId"]; strings.HasSuffix(record.EventSourceARN, ".fifo") && group != "" {
				key = record.EventSourceARN + "#" + group
			}
			groups[key] = append(groups[key], i)
		}
		ctx, finish := opts.invocation(ctx, "sqs", &seen, "pubsub")
		defer finish()
		failed := make([]bool, len(event.Records))
		jobs := make(chan []int, len(groups))
		for _, indices := range groups {
			jobs <- indices
		}
		close(jobs)
		var workers sync.WaitGroup
		for range min(len(groups), max(1, opts.Workers)) {
			workers.Go(func() {
				for indices := range jobs {
					blocked := false
					for _, i := range indices {
						blocked = blocked || handleSQS(ctx, event.Records[i], handler, opts) != nil
						failed[i] = blocked
					}
				}
			})
		}
		workers.Wait()
		for i, bad := range failed {
			if bad {
				response.BatchItemFailures = append(response.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: event.Records[i].MessageId})
			}
		}
		return response, nil
	}
}

func handleSQS[T any](ctx context.Context, record events.SQSMessage, handler func(context.Context, queue.Message[T]) error, opts SQSOptions) error {
	if record.EventSource != "aws:sqs" || strings.TrimSpace(record.EventSourceARN) == "" ||
		(strings.HasSuffix(record.EventSourceARN, ".fifo") && strings.TrimSpace(record.Attributes["MessageGroupId"]) == "") {
		err := invalid("SQS record metadata")
		opts.report(err)
		return err
	}
	attrs := make(map[string]string, len(record.MessageAttributes))
	for key, val := range record.MessageAttributes {
		if val.StringValue != nil {
			attrs[key] = *val.StringValue
		}
	}
	count, _ := strconv.Atoi(record.Attributes["ApproximateReceiveCount"])
	wire := queue.Message[[]byte]{ID: record.MessageId, Body: []byte(record.Body), Attributes: attrs, ReceiveCount: max(1, count)}
	decoded, err := queue.DecodeJSON[T](wire, opts.Envelope)
	return process(ctx, opts.Config, Delivery{Source: "sqs", ARN: record.EventSourceARN, ID: wire.ID, Body: wire.Body, Headers: decoded.Attributes}, decoded, err, handler)
}
