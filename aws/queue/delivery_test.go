package queue

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPermanentAndPanic(t *testing.T) {
	original := errors.New("invalid receipt")
	err := errors.Join(errors.New("outer"), Permanent(original))
	if !IsPermanent(err) || !errors.Is(err, original) || Permanent(nil) != nil {
		t.Fatal(err)
	}
	if err := RunHandler(t.Context(), 0, func(context.Context, int) error { panic("sensitive") }); err == nil || IsPermanent(err) {
		t.Fatal(err)
	}
}

func TestRetryDelay(t *testing.T) {
	if got := retryDelay(1, time.Second, 30*time.Second); got != time.Second {
		t.Fatal(got)
	}
	got := retryDelay(10000000, time.Second, 30*time.Second)
	if got < 15*time.Second || got > 30*time.Second {
		t.Fatal(got)
	}
}

func TestEnvelopes(t *testing.T) {
	tests := []struct {
		mode Envelope
		wire string
		want int
	}{
		{SNS, `{"Type":"Notification","TopicArn":"arn:aws:sns:us-east-1:123456789012:orders","Message":"7"}`, 7},
		{EventBridge, `{"id":"a","source":"orders","detail-type":"saved","detail":8}`, 8},
		{SNS, `{"Type":"SubscriptionConfirmation","TopicArn":"arn:aws:sns:us-east-1:123456789012:orders","Message":"7"}`, 0},
		{EventBridge, `{"detail":8}`, 0},
	}
	for _, test := range tests {
		decoded, err := DecodeJSON[int](Message[[]byte]{ID: "one", Body: []byte(test.wire)}, test.mode)
		if decoded.ID != "one" || decoded.Body != test.want || IsPermanent(err) != (test.want == 0) {
			t.Fatal(test, decoded, err)
		}
	}
	s3 := `{"Records":[{"eventSource":"aws:s3","s3":{"bucket":{"name":"inbox"},"object":{"key":"one"}}},{"eventSource":"aws:s3","s3":{"bucket":{"name":"inbox"},"object":{"key":"two"}}}]}`
	decoded, err := DecodeJSON[struct{ Records []any }](Message[[]byte]{Body: []byte(s3)}, S3)
	if err != nil || len(decoded.Body.Records) != 2 {
		t.Fatal(decoded, err)
	}
}

func FuzzDecodeJSON(f *testing.F) {
	f.Add("sns", []byte(`{"Type":"Notification"}`))
	f.Add("eventbridge", []byte(`{"source":"app","id":"1","detail-type":"saved","detail":{"_go_engine_headers":{"traceparent":"x"}}}`))
	f.Fuzz(func(t *testing.T, mode string, body []byte) {
		_, _ = DecodeJSON[any](Message[[]byte]{Body: body}, Envelope(mode))
	})
}
