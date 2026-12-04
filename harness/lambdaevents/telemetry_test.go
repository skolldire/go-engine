package lambdaevents_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestRecordTraceAndFlushFailure(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	event, _ := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", 1, 2)
	parents := []string{"00-00000000000000000000000000000001-000000000000000a-01", "00-00000000000000000000000000000002-000000000000000b-01"}
	for i, parent := range parents {
		event.Records[i].MessageAttributes = map[string]events.SQSMessageAttribute{"traceparent": {StringValue: &parent}}
	}
	flushErr := errors.New("exporter unavailable")
	var observed error
	handle := lambdaevents.SQS(func(context.Context, queue.Message[int]) error { return nil }, lambdaevents.SQSOptions{Config: lambdaevents.Config{
		Dependencies: lambdaevents.Dependencies{
			Tracer: provider.Tracer("test"),
			ExtractHeaders: func(ctx context.Context, headers map[string]string) context.Context {
				return propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier(headers))
			},
			ForceFlush: func(context.Context) error { return flushErr },
			OnError:    func(err error) { observed = err },
		},
	}})
	response, err := handle(t.Context(), event)
	if err != nil || len(response.BatchItemFailures) != 0 || !errors.Is(observed, flushErr) {
		t.Fatal(response, observed, err)
	}
	spans := recorder.Ended()
	if len(spans) != 3 {
		t.Fatal(len(spans))
	}
	for _, span := range spans[:2] {
		var i int
		for _, attr := range span.Attributes() {
			if attr.Key == "messaging.message.id" && attr.Value.AsString() == "2" {
				i = 1
			}
		}
		parent := span.Parent()
		links := span.Links()
		if !parent.IsRemote() || parent.TraceID().String() != parents[i][3:35] || parent.SpanID().String() != parents[i][36:52] || len(links) != 1 || links[0].SpanContext.SpanID() != spans[2].SpanContext().SpanID() || links[0].SpanContext.TraceID() != spans[2].SpanContext().TraceID() {
			t.Fatal(span.Name(), parent, links)
		}
	}
}
