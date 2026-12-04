package lambdaevents_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/aws/kinesis"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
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
	k, err := lambdatest.Kinesis("stream", "shard", "key", 1, 2, 3)
	if err != nil {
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
	if err != nil || !slices.Equal(lambdatest.KinesisCheckpoints(r), []string{"2"}) {
		t.Fatal(r, err)
	}
	var records []lambdatest.DynamoDBRecord
	for i := 1; i <= 3; i++ {
		records = append(records, lambdatest.DynamoDBRecord{
			Operation: dynamodbstreams.Insert,
			Keys:      map[string]events.DynamoDBAttributeValue{"count": events.NewNumberAttribute(strconv.Itoa(i))},
		})
	}
	d := lambdatest.DynamoDBStream("stream", records...)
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
	if err != nil || !slices.Equal(lambdatest.DynamoDBCheckpoints(dr), []string{"2"}) {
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

func TestSQSMalformedRecords(t *testing.T) {
	event, err := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders.fifo", 1, 2, 3, 4, 5)
	if err != nil {
		t.Fatal(err)
	}
	event.Records[0].Attributes["MessageGroupId"] = "healthy"
	event.Records[1].EventSourceARN = ""
	event.Records[2].Attributes["MessageGroupId"] = "blocked"
	event.Records[2].EventSource = "invalid"
	event.Records[3].Attributes["MessageGroupId"] = "blocked"
	var processed []int
	handler := lambdaevents.SQS(func(_ context.Context, msg queue.Message[int]) error {
		processed = append(processed, msg.Body)
		return nil
	}, lambdaevents.SQSOptions{})
	response, err := handler(t.Context(), event)
	if err != nil || !slices.Equal(lambdatest.FailedIDs(response), []string{"2", "3", "4", "5"}) || !slices.Equal(processed, []int{1}) {
		t.Fatal(response, processed, err)
	}

	event.Records[4].MessageId = ""
	processed = nil
	response, err = handler(t.Context(), event)
	if err == nil || len(response.BatchItemFailures) != 0 || len(processed) != 0 {
		t.Fatal(response, processed, err)
	}
}

func TestDynamoDBRemoveFixture(t *testing.T) {
	keys := map[string]events.DynamoDBAttributeValue{"id": events.NewStringAttribute("42")}
	record := lambdatest.DynamoDBRecord{Operation: "REMOVE", Keys: keys, OldImage: keys}
	stream := lambdatest.DynamoDBStream("stream", record, record)
	consume := lambdaevents.DynamoDBStream(func(_ context.Context, change dynamodbstreams.Change[map[string]string]) error {
		if change.Old == nil || (*change.Old)["id"] != "42" {
			t.Error(change)
		}
		return errors.New("retry")
	}, lambdaevents.DefaultConfig())
	checkpoint, err := consume(t.Context(), stream)
	if err != nil || !slices.Equal(lambdatest.DynamoDBCheckpoints(checkpoint), []string{"1"}) {
		t.Fatal(checkpoint, err)
	}
}
