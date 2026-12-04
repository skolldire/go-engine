package lambdaevents_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
)

func TestNotificationAdapters(t *testing.T) {
	handler := func(_ context.Context, msg queue.Message[int]) error {
		if msg.Body != 42 {
			t.Errorf("body: %d", msg.Body)
		}
		return nil
	}
	var sns events.SNSEvent
	if err := json.Unmarshal([]byte(`{"Records":[{"EventSource":"aws:sns","Sns":{"Type":"Notification","TopicArn":"arn:aws:sns:us-east-1:123456789012:orders","MessageId":"1","Message":"42"}}]}`), &sns); err != nil {
		t.Fatal(err)
	}
	if err := lambdaevents.SNS(handler, lambdaevents.Config{})(t.Context(), sns); err != nil {
		t.Fatal(err)
	}
	var bridge events.CloudWatchEvent
	if err := json.Unmarshal([]byte(`{"id":"1","source":"orders","detail-type":"saved","detail":42}`), &bridge); err != nil {
		t.Fatal(err)
	}
	if err := lambdaevents.EventBridge(handler, lambdaevents.Config{})(t.Context(), bridge); err != nil {
		t.Fatal(err)
	}
	var s3 events.S3Event
	if err := json.Unmarshal([]byte(`{"Records":[{"eventSource":"aws:s3","eventName":"ObjectCreated:Put","s3":{"bucket":{"name":"orders"},"object":{"key":"a+b%2Bc","sequencer":"12"}}}]}`), &s3); err != nil {
		t.Fatal(err)
	}
	if err := lambdaevents.S3(func(_ context.Context, record lambdaevents.S3Record) error {
		if record.Bucket != "orders" || record.Key != "a b+c" || record.Sequencer != "12" {
			t.Error(record)
		}
		return nil
	}, lambdaevents.Config{})(t.Context(), s3); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPV2(t *testing.T) {
	var event events.APIGatewayV2HTTPRequest
	if err := json.Unmarshal([]byte(`{"version":"2.0","rawPath":"/orders","rawQueryString":"page=2","cookies":["tenant=a"],"body":"AAE=","isBase64Encoded":true,"requestContext":{"http":{"method":"POST","sourceIp":"127.0.0.1"}}}`), &event); err != nil {
		t.Fatal(err)
	}
	handler := lambdaevents.HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/orders" || r.URL.Query().Get("page") != "2" || r.Header.Get("Cookie") != "tenant=a" || r.ContentLength != 2 {
			t.Error(r)
		}
		http.SetCookie(w, &http.Cookie{Name: "hello", Value: "world", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte{255})
	}))
	response, err := handler(t.Context(), event)
	if err != nil || response.StatusCode != 201 || len(response.Cookies) != 1 || !response.IsBase64Encoded || response.Body != "/w==" {
		t.Fatal(response, err)
	}
}

func TestPermanentFailureAcknowledgement(t *testing.T) {
	event, _ := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", 42)
	for _, sinkErr := range []error{nil, errors.New("sink unavailable")} {
		handle := lambdaevents.SQS(func(context.Context, queue.Message[int]) error { return queue.Permanent(errors.New("secret")) }, lambdaevents.SQSOptions{Config: lambdaevents.Config{Dependencies: lambdaevents.Dependencies{
			DeadLetter: func(_ context.Context, delivery lambdaevents.Delivery) error {
				if delivery.ID != "1" || string(delivery.Body) != "42" || delivery.Reason != "permanent_failure" {
					t.Error(delivery)
				}
				return sinkErr
			},
		}}})
		response, err := handle(t.Context(), event)
		if err != nil || (len(response.BatchItemFailures) != 0) != (sinkErr != nil) {
			t.Fatal(response, err)
		}
	}
}

type inboxRecorder map[string]string

func (inbox inboxRecorder) Accept(_ context.Context, consumer, id, fingerprint string) (bool, error) {
	key := consumer + id
	previous, seen := inbox[key]
	if seen && previous != fingerprint {
		return false, errors.New("conflicting delivery")
	}
	inbox[key] = fingerprint
	return !seen, nil
}

func TestInboxIsolatesConsumersAndSources(t *testing.T) {
	seen := make(inboxRecorder)
	type txKey struct{}
	transactions := func(ctx context.Context, run func(context.Context) error) error {
		return run(context.WithValue(ctx, txKey{}, true))
	}
	calls := 0
	run := func(ctx context.Context) error {
		if ctx.Value(txKey{}) != true {
			t.Error("handler ran outside transaction")
		}
		calls++
		return nil
	}
	for _, consumer := range []string{"worker-a", "worker-b"} {
		deduplicate, err := lambdaevents.DeduplicateWithInbox(consumer, seen, transactions)
		if err != nil {
			t.Fatal(err)
		}
		for _, arn := range []string{"queue-a", "queue-a", "queue-b"} {
			if err := deduplicate(t.Context(), lambdaevents.Delivery{Source: "sqs", ARN: arn, ID: "42", Body: []byte("body")}, run); err != nil {
				t.Fatal(err)
			}
		}
	}
	if calls != 4 {
		t.Fatal(calls)
	}
}

func TestMappingValidation(t *testing.T) {
	config := lambdaevents.DefaultConfig()
	if err := config.ValidateMapping(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"ReportBatchItemFailures"}} {
		config.Dependencies.MappingResponses = func(context.Context) ([]string, error) {
			return flags, nil
		}
		if err := config.ValidateMapping(t.Context()); (err == nil) != (len(flags) == 1) {
			t.Fatal(flags, err)
		}
	}
}
