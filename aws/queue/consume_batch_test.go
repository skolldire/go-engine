package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
)

type sqsTransport func(*http.Request) (*http.Response, error)

func (f sqsTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func sqsResponse(t *testing.T, body any) (*http.Response, error) {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/x-amz-json-1.0"}}, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
}

func testSQSClient(t *testing.T, transport sqsTransport) *Client {
	t.Helper()
	cfg := core.DefaultConfig()
	cfg.Region, cfg.Endpoint = "us-east-1", "https://example.com"
	session, err := core.Load(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Name: "orders"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	native := session.Raw()
	native.Credentials = aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: "test", SecretAccessKey: "test"}, nil
	})
	native.HTTPClient = &http.Client{Transport: transport}
	client.sdk = sqs.NewFromConfig(native)
	client.url = "https://example.com/123/orders"
	return client
}

type batchEntry struct {
	ID      string `json:"Id"`
	Receipt string `json:"ReceiptHandle"`
}

func TestConsumerBatchesAndRetriesPartialAck(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var acknowledged int
	client := testSQSClient(t, func(r *http.Request) (*http.Response, error) {
		var input struct {
			MaxNumberOfMessages int
			Entries             []batchEntry
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			return nil, err
		}
		switch r.Header.Get("X-Amz-Target") {
		case "AmazonSQS.ReceiveMessage":
			if input.MaxNumberOfMessages != 10 {
				t.Errorf("receive capacity: %d", input.MaxNumberOfMessages)
			}
			messages := make([]map[string]string, 10)
			for i := range messages {
				messages[i] = map[string]string{"MessageId": fmt.Sprint(i), "ReceiptHandle": fmt.Sprint(i), "Body": "42"}
			}
			return sqsResponse(t, map[string]any{"Messages": messages})
		case "AmazonSQS.DeleteMessageBatch":
			acknowledged++
			succeeded := []map[string]string{}
			failed := []map[string]any{}
			if acknowledged == 1 {
				if len(input.Entries) != 10 {
					t.Errorf("first ack batch: %d", len(input.Entries))
				}
				failed = append(failed, map[string]any{"Id": input.Entries[0].ID, "Code": "InternalError", "SenderFault": false})
				input.Entries = input.Entries[1:]
			} else {
				if len(input.Entries) != 1 {
					t.Errorf("retry ack batch: %d", len(input.Entries))
				}
				cancel()
			}
			for _, entry := range input.Entries {
				succeeded = append(succeeded, map[string]string{"Id": entry.ID})
			}
			return sqsResponse(t, map[string]any{"Successful": succeeded, "Failed": failed})
		default:
			return nil, fmt.Errorf("unexpected operation: %s", r.Header.Get("X-Amz-Target"))
		}
	})
	opts := DefaultConsumeOptions()
	opts.Workers = 10
	opts.AckWindow = 100 * time.Millisecond
	err := client.Consume(ctx, func(context.Context, Message[[]byte]) error { return nil }, opts)
	if !errors.Is(err, context.Canceled) || acknowledged != 2 {
		t.Fatal(acknowledged, err)
	}
}

func TestConsumerVisibilityBatchIsolatesEntryFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var once sync.Once
	extended := make(chan struct{})
	client := testSQSClient(t, func(r *http.Request) (*http.Response, error) {
		var input struct{ Entries []batchEntry }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			return nil, err
		}
		switch r.Header.Get("X-Amz-Target") {
		case "AmazonSQS.ReceiveMessage":
			return sqsResponse(t, map[string]any{"Messages": []map[string]string{
				{"MessageId": "bad", "ReceiptHandle": "bad", "Body": "42"},
				{"MessageId": "good", "ReceiptHandle": "good", "Body": "42"},
			}})
		case "AmazonSQS.ChangeMessageVisibilityBatch":
			if len(input.Entries) != 2 {
				t.Errorf("visibility batch: %v", input.Entries)
			}
			var good, bad string
			for _, entry := range input.Entries {
				if entry.Receipt == "bad" {
					bad = entry.ID
				} else {
					good = entry.ID
				}
			}
			once.Do(func() { close(extended) })
			return sqsResponse(t, map[string]any{
				"Successful": []map[string]string{{"Id": good}},
				"Failed":     []map[string]any{{"Id": bad, "Code": "ReceiptHandleIsInvalid", "SenderFault": true}},
			})
		case "AmazonSQS.DeleteMessageBatch":
			if len(input.Entries) != 1 || input.Entries[0].Receipt != "good" {
				t.Errorf("ack: %v", input.Entries)
			}
			cancel()
			return sqsResponse(t, map[string]any{"Successful": []map[string]string{{"Id": input.Entries[0].ID}}})
		default:
			return nil, fmt.Errorf("unexpected operation: %s", r.Header.Get("X-Amz-Target"))
		}
	})
	opts := DefaultConsumeOptions()
	opts.Workers = 2
	opts.Visibility = 2 * time.Second
	failures := make(chan error, 2)
	opts.OnHandlerError = func(err error) { failures <- err }
	err := client.Consume(ctx, func(ctx context.Context, msg Message[[]byte]) error {
		if msg.ID == "bad" {
			<-ctx.Done()
			return ctx.Err()
		}
		select {
		case <-extended:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}, opts)
	if !errors.Is(err, context.Canceled) || len(failures) != 1 {
		t.Fatal(err, len(failures))
	}
}

func TestConsumerBackoffAndDeadLetterFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	sinkErr := errors.New("dead letter queue unavailable")
	var calls int
	client := testSQSClient(t, func(r *http.Request) (*http.Response, error) {
		switch r.Header.Get("X-Amz-Target") {
		case "AmazonSQS.ReceiveMessage":
			return sqsResponse(t, map[string]any{"Messages": []map[string]any{{
				"MessageId": "order", "ReceiptHandle": "receipt", "Body": "42", "Attributes": map[string]string{"ApproximateReceiveCount": "4"},
			}}})
		case "AmazonSQS.ChangeMessageVisibility":
			var input struct {
				VisibilityTimeout int
				ReceiptHandle     string
			}
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				return nil, err
			}
			if input.ReceiptHandle != "receipt" || input.VisibilityTimeout < 4 || input.VisibilityTimeout > 8 {
				t.Error(input)
			}
			calls++
			cancel()
			return sqsResponse(t, map[string]any{})
		default:
			return nil, fmt.Errorf("unexpected operation %s", r.Header.Get("X-Amz-Target"))
		}
	})
	opts := DefaultConsumeOptions()
	opts.RetryBase, opts.RetryMax = time.Second, 8*time.Second
	opts.DeadLetter = func(_ context.Context, delivery DeadLetterDelivery) error {
		if delivery.ID != "order" || delivery.ReceiveCount != 4 || delivery.Reason != "permanent_failure" {
			t.Error(delivery)
		}
		return sinkErr
	}
	opts.OnHandlerError = func(err error) {
		if !errors.Is(err, sinkErr) {
			t.Error(err)
		}
	}
	err := client.Consume(ctx, func(context.Context, Message[[]byte]) error { return Permanent(errors.New("bad order")) }, opts)
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatal(calls, err)
	}
}

func TestConsumerTimeoutDoesNotAcknowledge(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var received int
	client := testSQSClient(t, func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("X-Amz-Target") != "AmazonSQS.ReceiveMessage" {
			t.Error("expired delivery reached an acknowledgement operation")
			stop()
			return nil, context.Canceled
		}
		received++
		if received == 1 {
			return nil, io.ErrUnexpectedEOF
		}
		return sqsResponse(t, map[string]any{"Messages": []map[string]string{
			{"MessageId": "expired", "ReceiptHandle": "expired", "Body": "{}"},
		}})
	})
	opts := DefaultConsumeOptions()
	opts.TransportAttempts = 2
	opts.MessageTimeout = 20 * time.Millisecond
	var observed error
	opts.OnHandlerError = func(err error) { observed = err; stop() }
	err := client.Consume(ctx, func(ctx context.Context, _ Message[[]byte]) error {
		<-ctx.Done()
		return nil
	}, opts)
	if !errors.Is(err, context.Canceled) || !errors.Is(observed, ErrMessageTimeout) || received != 2 {
		t.Fatal(received, observed, err)
	}
}
