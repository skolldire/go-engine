package lambdaevents_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/aws/kinesis"
	"github.com/skolldire/go-engine/aws/lambda"
	"github.com/skolldire/go-engine/aws/lambda/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
)

func ExampleSQS() {
	event, _ := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", 42)
	handle := lambdaevents.SQS(func(_ context.Context, msg queue.Message[int]) error {
		fmt.Println(msg.Body)
		return nil
	}, lambdaevents.SQSOptions{})
	_, _ = handle(context.Background(), event)
	// Output: 42
}

func TestSQSFailures(t *testing.T) {
	for _, fifo := range []bool{false, true} {
		suffix := ""
		if fifo {
			suffix = ".fifo"
		}
		event, _ := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders"+suffix, 1, 2, 3, 4, 5)
		for i := range event.Records {
			group := "a"
			if i == 1 || i == 4 {
				group = "b"
			}
			event.Records[i].Attributes["MessageGroupId"] = group
		}
		handler := lambdaevents.SQS(func(_ context.Context, msg queue.Message[int]) error {
			if msg.Body == 3 {
				panic("fault")
			}
			if fifo && msg.Body == 4 {
				t.Error("later FIFO delivery ran")
			}
			return nil
		}, lambdaevents.SQSOptions{Config: lambdaevents.Config{Workers: 3}})
		response, err := handler(t.Context(), event)
		want := []string{"3"}
		if fifo {
			want = append(want, "4")
		}
		if err != nil || !slices.Equal(lambdatest.FailedIDs(response), want) {
			t.Fatal(response, err)
		}
	}
}

func TestDeadlineAndFlush(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	event, _ := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", 1, 2)
	calls, flushed := 0, false
	f := lambdaevents.SQS(func(context.Context, queue.Message[int]) error { calls++; return nil }, lambdaevents.SQSOptions{Config: lambdaevents.Config{
		DeadlineMargin: time.Second, Dependencies: lambdaevents.Dependencies{ForceFlush: func(ctx context.Context) error { flushed = ctx.Err() == nil; return nil }},
	}})
	result, err := f(ctx, event)
	if err != nil || calls != 0 || !flushed || !slices.Equal(lambdatest.FailedIDs(result), []string{"1", "2"}) {
		t.Fatal(result, calls, flushed, err)
	}
}

func TestStreamCheckpoints(t *testing.T) {
	records := []byte(`{"Records":[{"eventSource":"aws:kinesis","eventID":"shard:1","kinesis":{"sequenceNumber":"1","data":"MQ=="}},{"eventSource":"aws:kinesis","eventID":"shard:2","kinesis":{"sequenceNumber":"2","data":"Mg=="}},{"eventSource":"aws:kinesis","eventID":"shard:3","kinesis":{"sequenceNumber":"3","data":"Mw=="}}]}`)
	var k events.KinesisEvent
	if err := json.Unmarshal(records, &k); err != nil {
		t.Fatal(err)
	}
	f := lambdaevents.Kinesis(func(_ context.Context, record kinesis.Record[int]) error {
		if record.Value == 3 {
			t.Fatal("record beyond failed checkpoint")
		}
		if record.Value == 2 {
			return errors.New("retry")
		}
		return nil
	}, lambdaevents.Config{})
	r, err := f(t.Context(), k)
	if err != nil || len(r.BatchItemFailures) != 1 || r.BatchItemFailures[0].ItemIdentifier != "2" {
		t.Fatal(r, err)
	}
	var d events.DynamoDBEvent
	for i := 1; i <= 3; i++ {
		var record events.DynamoDBEventRecord
		err := json.Unmarshal(fmt.Appendf(nil, `{"eventSource":"aws:dynamodb","eventID":"id%d","eventName":"INSERT","dynamodb":{"SequenceNumber":"%d","Keys":{"count":{"N":"%d"}}}}`, i, i, i), &record)
		if err != nil {
			t.Fatal(err)
		}
		d.Records = append(d.Records, record)
	}
	type item struct {
		Count int `dynamodbav:"count"`
	}
	g := lambdaevents.DynamoDBStream(func(_ context.Context, change dynamodbstreams.Change[item]) error {
		if change.Key.Count == 3 {
			t.Fatal("record beyond failed checkpoint")
		}
		if change.Key.Count == 2 {
			return errors.New("retry")
		}
		return nil
	}, lambdaevents.Config{})
	dr, err := g(t.Context(), d)
	if err != nil || len(dr.BatchItemFailures) != 1 || dr.BatchItemFailures[0].ItemIdentifier != "2" {
		t.Fatal(dr, err)
	}
}

func FuzzSQS(f *testing.F) {
	f.Add([]byte(`{"Records":[]}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		var event events.SQSEvent
		if json.Unmarshal(body, &event) != nil {
			return
		}
		handle := lambdaevents.SQS(func(context.Context, queue.Message[any]) error { return nil }, lambdaevents.SQSOptions{})
		_, _ = handle(t.Context(), event)
	})
}
