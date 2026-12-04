package lambdaevents_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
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

func TestInvocationFaaSAttributes(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	handler := lambdaevents.HTTPWithConfig(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), lambdaevents.Config{Dependencies: lambdaevents.Dependencies{Tracer: provider.Tracer("test")}})
	const arn = "arn:aws:lambda:us-east-1:123456789012:function:orders:live"
	for _, id := range []string{"first", "second"} {
		ctx := lambdacontext.NewContext(t.Context(), &lambdacontext.LambdaContext{AwsRequestID: id, InvokedFunctionArn: arn})
		event := events.APIGatewayV2HTTPRequest{Version: "2.0", RawPath: "/"}
		event.RequestContext.HTTP.Method = http.MethodGet
		if _, err := handler(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2", len(spans))
	}
	for i, span := range spans {
		attrs := make(map[string]any)
		for _, attr := range span.Attributes() {
			attrs[string(attr.Key)] = attr.Value.AsInterface()
		}
		if attrs["faas.invocation_id"] != nil || attrs["faas.trigger"] != "http" || attrs["faas.invocation.id"] != []string{"first", "second"}[i] ||
			attrs["faas.coldstart"] != (i == 0) || attrs["aws.lambda.invoked_arn"] != arn || attrs["cloud.resource_id"] != strings.TrimSuffix(arn, ":live") {
			t.Fatalf("invocation %d attributes: %v", i, attrs)
		}
	}
}

func TestEventBridgeInvocationTrigger(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	handler := lambdaevents.EventBridge(func(context.Context, queue.Message[map[string]any]) error {
		return nil
	}, lambdaevents.Config{Dependencies: lambdaevents.Dependencies{Tracer: provider.Tracer("test")}})
	for _, tc := range []struct{ source, detailType, want string }{
		{"aws.events", "Scheduled Event", "timer"},
		{"orders", "order.saved", "pubsub"},
		{"orders", "Scheduled Event", "pubsub"},
		{"aws.events", "other event", "pubsub"},
	} {
		t.Run(tc.source+"/"+tc.detailType, func(t *testing.T) {
			err := handler(t.Context(), events.CloudWatchEvent{
				ID: "event", Source: tc.source, DetailType: tc.detailType, Detail: []byte(`{}`),
			})
			if err != nil {
				t.Fatal(err)
			}
			spans := recorder.Ended()
			recorder.Reset()
			if len(spans) != 2 || spans[1].Name() != "eventbridge batch" {
				t.Fatalf("unexpected spans: %v", spans)
			}
			for _, attr := range spans[1].Attributes() {
				if string(attr.Key) == "faas.trigger" && attr.Value.AsString() == tc.want {
					return
				}
			}
			t.Fatalf("want faas.trigger=%s, got %v", tc.want, spans[1].Attributes())
		})
	}
}
