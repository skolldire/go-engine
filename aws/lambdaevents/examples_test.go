package lambdaevents_test

import (
	"context"
	"fmt"
	"html"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/aws/kinesis"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
)

func exampleResult[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func ExampleKinesis() {
	event := exampleResult(lambdatest.Kinesis("arn:aws:kinesis:us-east-1:123456789012:stream/orders", "shardId-000000000000", "order-42", 42))
	handler := lambdaevents.Kinesis(func(_ context.Context, record kinesis.Record[int]) error {
		fmt.Println(record.Key, record.Value)
		return nil
	}, lambdaevents.DefaultConfig())
	result := exampleResult(handler(context.Background(), event))
	fmt.Println(lambdatest.KinesisCheckpoints(result))
	// Output:
	// order-42 42
	// []
}

func ExampleDynamoDBStream() {
	type order struct {
		ID string `dynamodbav:"id"`
	}
	keys := map[string]events.DynamoDBAttributeValue{"id": events.NewStringAttribute("order-42")}
	event := lambdatest.DynamoDBStream("arn:aws:dynamodb:us-east-1:123456789012:table/orders/stream/2026-01-01T00:00:00.000", lambdatest.DynamoDBRecord{
		Operation: "INSERT", Keys: keys, NewImage: keys,
	})
	handler := lambdaevents.DynamoDBStream(func(_ context.Context, change dynamodbstreams.Change[order]) error {
		fmt.Println(change.Operation, change.New.ID)
		return nil
	}, lambdaevents.DefaultConfig())
	result := exampleResult(handler(context.Background(), event))
	fmt.Println(lambdatest.DynamoDBCheckpoints(result))
	// Output:
	// INSERT order-42
	// []
}

func ExampleSNS() {
	event := exampleResult(lambdatest.SNS("arn:aws:sns:us-east-1:123456789012:orders", 42))
	handler := lambdaevents.SNS(func(_ context.Context, msg queue.Message[int]) error {
		fmt.Println(msg.Body)
		return nil
	}, lambdaevents.DefaultConfig())
	if err := handler(context.Background(), event); err != nil {
		panic(err)
	}
	// Output: 42
}

func ExampleEventBridge() {
	type order struct{ Quantity int }
	event := exampleResult(lambdatest.EventBridge("order-42", "checkout", "order.saved", order{Quantity: 2}))
	handler := lambdaevents.EventBridge(func(_ context.Context, msg queue.Message[order]) error {
		fmt.Println(msg.ID, msg.Body.Quantity)
		return nil
	}, lambdaevents.DefaultConfig())
	if err := handler(context.Background(), event); err != nil {
		panic(err)
	}
	// Output: order-42 2
}

func ExampleS3() {
	event := lambdatest.S3("orders", "receipts/order 42.pdf")
	handler := lambdaevents.S3(func(_ context.Context, record lambdaevents.S3Record) error {
		fmt.Println(record.Bucket, record.Key)
		return nil
	}, lambdaevents.DefaultConfig())
	if err := handler(context.Background(), event); err != nil {
		panic(err)
	}
	// Output: orders receipts/order 42.pdf
}

func ExampleHTTP() {
	handler := lambdaevents.HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, html.EscapeString(r.URL.Query().Get("id")))
	}))
	event := events.APIGatewayV2HTTPRequest{Version: "2.0", RawPath: "/orders", RawQueryString: "id=42"}
	event.RequestContext.HTTP.Method = http.MethodGet
	response := exampleResult(handler(context.Background(), event))
	fmt.Println(response.StatusCode, response.Body)
	// Output: 200 42
}
