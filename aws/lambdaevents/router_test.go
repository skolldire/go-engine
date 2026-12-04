package lambdaevents_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/aws/kinesis"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
)

func TestRouterDispatchesTypedEvents(t *testing.T) {
	sqs := exampleResult(lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", 42))
	stream := exampleResult(lambdatest.Kinesis("stream", "shard", "orders", 42))
	dynamo := lambdatest.DynamoDBStream("stream", lambdatest.DynamoDBRecord{
		Operation: dynamodbstreams.Insert,
		Keys:      map[string]events.DynamoDBAttributeValue{"id": events.NewStringAttribute("42")},
	})
	sns := exampleResult(lambdatest.SNS("arn:aws:sns:us-east-1:123456789012:orders", 42))
	bridge := exampleResult(lambdatest.EventBridge("id", "orders", "order.saved", struct{ ID int }{42}))
	s3 := lambdatest.S3("orders", "42")
	httpEvent := events.APIGatewayV2HTTPRequest{Version: "2.0", RawPath: "/42"}
	httpEvent.RequestContext.HTTP.Method = "GET"
	for _, tc := range []struct {
		name  string
		event any
	}{
		{"sqs", sqs},
		{"kinesis", stream},
		{"dynamodb", dynamo},
		{"sns", sns},
		{"eventbridge", bridge},
		{"s3", s3},
		{"http", httpEvent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			called := func(source string, id any) error {
				calls = append(calls, fmt.Sprint(source, ":", id))
				return nil
			}
			config := lambdaevents.DefaultConfig()
			handle := lambdaevents.Router(lambdaevents.Routes{
				SQS: lambdaevents.SQS(func(_ context.Context, m queue.Message[int]) error {
					return called("sqs", m.Body)
				}, lambdaevents.SQSOptions{}),
				Kinesis: lambdaevents.Kinesis(func(_ context.Context, r kinesis.Record[int]) error {
					return called("kinesis", r.Value)
				}, config),
				DynamoDBStream: lambdaevents.DynamoDBStream(func(_ context.Context, c dynamodbstreams.Change[map[string]string]) error {
					return called("dynamodb", c.Key["id"])
				}, config),
				SNS: lambdaevents.SNS(func(_ context.Context, m queue.Message[int]) error {
					return called("sns", m.Body)
				}, config),
				EventBridge: lambdaevents.EventBridge(func(_ context.Context, m queue.Message[struct{ ID int }]) error {
					return called("eventbridge", m.Body.ID)
				}, config),
				S3: lambdaevents.S3(func(_ context.Context, r lambdaevents.S3Record) error {
					return called("s3", r.Key)
				}, config),
				HTTP: lambdaevents.HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					_ = called("http", r.URL.Path[1:])
					w.WriteHeader(http.StatusAccepted)
				})),
			})
			result, err := handle(t.Context(), exampleResult(json.Marshal(tc.event)))
			if err != nil || !slices.Equal(calls, []string{tc.name + ":42"}) {
				t.Fatal(result, calls, err)
			}
			if tc.name == "http" && result.(events.APIGatewayV2HTTPResponse).StatusCode != http.StatusAccepted {
				t.Fatal(result)
			}
		})
	}
}

func TestRouterPreservesPartialBatchResponse(t *testing.T) {
	event := exampleResult(lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", 1, 2))
	handle := lambdaevents.Router(lambdaevents.Routes{
		SQS: lambdaevents.SQS(func(_ context.Context, m queue.Message[int]) error {
			if m.Body == 2 {
				return errors.New("retry")
			}
			return nil
		}, lambdaevents.SQSOptions{}),
	})
	payload, err := lambda.NewHandler(handle).Invoke(t.Context(), exampleResult(json.Marshal(event)))
	var result events.SQSEventResponse
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload, &result); err != nil || !slices.Equal(lambdatest.FailedIDs(result), []string{"2"}) {
		t.Fatal(string(payload), err)
	}
}

func TestRouterRejectsUnknownAndAmbiguousEvents(t *testing.T) {
	for _, tc := range []struct {
		name, event string
		want        error
	}{
		{"bad json", `{`, lambdaevents.ErrUnknownEvent},
		{"empty", `{"Records":[]}`, lambdaevents.ErrUnknownEvent},
		{"nested business fields", `{"body":{"Records":[{"eventSource":"aws:sqs"}]}}`, lambdaevents.ErrUnknownEvent},
		{"unknown source", `{"Records":[{"eventSource":"aws:sqs-other"}]}`, lambdaevents.ErrUnknownEvent},
		{"wrong source key", `{"Records":[{"EventSource":"aws:sqs"}]}`, lambdaevents.ErrUnknownEvent},
		{"mixed batch", `{"Records":[{"eventSource":"aws:sqs"},{"eventSource":"aws:kinesis"}]}`, lambdaevents.ErrAmbiguousEvent},
		{"conflicting record keys", `{"Records":[{"eventSource":"aws:sqs","EventSource":"aws:sns"}]}`, lambdaevents.ErrAmbiguousEvent},
		{"duplicate source", `{"Records":[{"eventSource":"aws:sqs","eventSource":"aws:kinesis"}]}`, lambdaevents.ErrAmbiguousEvent},
		{"folded records key", `{"Records":[{"eventSource":"aws:sqs"}],"records":[]}`, lambdaevents.ErrAmbiguousEvent},
		{"mixed envelopes", `{"Records":[{"eventSource":"aws:sqs"}],"version":"0","detail-type":"saved","source":"orders","id":"1"}`, lambdaevents.ErrAmbiguousEvent},
		{"HTTP REST", `{"version":"1.0","httpMethod":"GET","requestContext":{}}`, lambdaevents.ErrUnknownEvent},
		{"ALB", `{"httpMethod":"GET","requestContext":{"elb":{"targetGroupArn":"arn:aws:elasticloadbalancing:targetgroup"}}}`, lambdaevents.ErrUnknownEvent},
		{"unconfigured", `{"Records":[{"eventSource":"aws:sqs"}]}`, lambdaevents.ErrUnconfiguredRoute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handle := lambdaevents.Router(lambdaevents.Routes{})
			result, err := handle(t.Context(), json.RawMessage(tc.event))
			if result != nil || !errors.Is(err, tc.want) {
				t.Fatal(result, err)
			}
		})
	}
}

func ExampleRouter() {
	handle := lambdaevents.Router(lambdaevents.Routes{
		HTTP: lambdaevents.HTTP(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "ready")
		})),
	})
	event := json.RawMessage(`{"version":"2.0","rawPath":"/health","requestContext":{"http":{"method":"GET"}}}`)
	response := exampleResult(handle(context.Background(), event)).(events.APIGatewayV2HTTPResponse)
	fmt.Println(response.StatusCode, response.Body)
	// Output: 200 ready
}

func FuzzRouter(f *testing.F) {
	f.Add([]byte(`{"Records":[{"eventSource":"aws:sqs"}]}`))
	f.Add([]byte(`{"Records":[{"eventSource":"aws:sqs","EventSource":"aws:sns"}]}`))
	f.Add([]byte(`{"version":"2.0","requestContext":{"http":{"method":"GET"}}}`))
	handle := lambdaevents.Router(lambdaevents.Routes{})
	f.Fuzz(func(t *testing.T, raw []byte) {
		result, err := handle(t.Context(), raw)
		if result != nil || err == nil {
			t.Fatal(result, err)
		}
	})
}

func TestRouterDirect(t *testing.T) {
	type request struct{ ID int }
	wantErr := errors.New("direct handler failed")
	route := lambdaevents.Router(lambdaevents.Routes{
		Direct: lambdaevents.Direct(func(_ context.Context, req request) (int, error) {
			if req.ID == 0 {
				return 0, wantErr
			}
			return req.ID, nil
		}),
	})
	response, err := route(t.Context(), json.RawMessage(`{"id":42,"version":"business-v1","source":"client"}`))
	if err != nil || response != 42 {
		t.Fatal(response, err)
	}
	if _, err := route(t.Context(), json.RawMessage(`{}`)); !errors.Is(err, wantErr) {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		raw  string
		want error
	}{
		{`{"Records":[{"eventSource":"aws:sqs"}]}`, lambdaevents.ErrUnconfiguredRoute},
		{`{"Records":[{"eventSource":"aws:unknown"}]}`, lambdaevents.ErrUnknownEvent},
		{`{"records":[]}`, lambdaevents.ErrUnknownEvent},
		{`{"requestContext":null}`, lambdaevents.ErrUnknownEvent},
		{`{"detail-type":"incomplete"}`, lambdaevents.ErrUnknownEvent},
		{`{"eventSource":"aws:sqs"}`, lambdaevents.ErrUnknownEvent},
		{`{"httpMethod":"GET"}`, lambdaevents.ErrUnknownEvent},
		{`{"Records":[],"requestContext":{}}`, lambdaevents.ErrAmbiguousEvent},
		{`{"id":`, lambdaevents.ErrUnknownEvent},
	} {
		result, err := route(t.Context(), json.RawMessage(tc.raw))
		if result != nil || !errors.Is(err, tc.want) {
			t.Errorf("%s: result=%v err=%v, want %v", tc.raw, result, err, tc.want)
		}
	}
}

func TestRouterDirectPreservesJSON(t *testing.T) {
	route := lambdaevents.Router(lambdaevents.Routes{
		Direct: func(_ context.Context, event json.RawMessage) (any, error) {
			return string(event), nil
		},
	})
	for _, input := range []string{` [1,2] `, `"order"`, `null`, `42`, `true`, ` {"id": 42} `} {
		result, err := route(t.Context(), json.RawMessage(input))
		if err != nil || result != input {
			t.Fatal(input, result, err)
		}
	}
}
