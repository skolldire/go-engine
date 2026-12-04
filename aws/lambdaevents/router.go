package lambdaevents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/aws/aws-lambda-go/events"
)

var (
	// ErrUnknownEvent identifies an event without a supported AWS envelope.
	ErrUnknownEvent = errors.New("unknown Lambda event")
	// ErrAmbiguousEvent identifies conflicting envelope or batch source markers.
	ErrAmbiguousEvent = errors.New("ambiguous Lambda event")
	// ErrUnconfiguredRoute identifies a recognized source without a handler.
	ErrUnconfiguredRoute = errors.New("lambda event route is not configured")
)

// Routes selects the handlers that can receive autodetected events.
// The zero value registers no handlers, so every invocation returns an error.
type Routes struct {
	// Direct handles JSON without AWS envelope markers. Use Direct to adapt a typed handler.
	Direct         func(context.Context, json.RawMessage) (any, error)
	SQS            func(context.Context, events.SQSEvent) (events.SQSEventResponse, error)
	DynamoDBStream func(context.Context, events.DynamoDBEvent) (events.DynamoDBEventResponse, error)
	Kinesis        func(context.Context, events.KinesisEvent) (events.KinesisEventResponse, error)
	SNS            func(context.Context, events.SNSEvent) error
	EventBridge    func(context.Context, events.CloudWatchEvent) error
	S3             func(context.Context, events.S3Event) error
	HTTP           func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
	HTTPV1         func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)
	WebSocket      func(context.Context, events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error)
}

type rawHandler func(context.Context, json.RawMessage) (any, error)

// Router dispatches using AWS envelope metadata and preserves the selected
// handler's response and error. Pass the returned function to lambda.Start.
func Router(routes Routes) func(context.Context, json.RawMessage) (any, error) {
	var seen atomic.Bool
	handlers := map[string]rawHandler{
		"aws:sqs":      routeResponse(routes.SQS),
		"aws:dynamodb": routeResponse(routes.DynamoDBStream),
		"aws:kinesis":  routeResponse(routes.Kinesis),
		"aws:sns":      routeNotification(routes.SNS),
		"eventbridge":  routeNotification(routes.EventBridge),
		"aws:s3":       routeNotification(routes.S3),
		"http-v2":      routeResponse(routes.HTTP),
		"http-v1":      routeResponse(routes.HTTPV1),
		"websocket":    routeResponse(routes.WebSocket),
	}
	return func(ctx context.Context, event json.RawMessage) (any, error) {
		ctx = context.WithValue(ctx, routedColdStart{}, !seen.Swap(true))
		source, err := detectSource(event)
		if err == nil && source == "" {
			if routes.Direct == nil {
				return nil, ErrUnknownEvent
			}
			return routes.Direct(ctx, event)
		}
		if err != nil {
			return nil, err
		}
		handler := handlers[source]
		if handler == nil {
			return nil, fmt.Errorf("%w: %s", ErrUnconfiguredRoute, source)
		}
		return handler(ctx, event)
	}
}

// Direct adapts a typed request-response handler to Routes.Direct.
func Direct[E, R any](handler func(context.Context, E) (R, error)) func(context.Context, json.RawMessage) (any, error) {
	return routeResponse(handler)
}

func routeResponse[E, R any](handler func(context.Context, E) (R, error)) rawHandler {
	if handler == nil {
		return nil
	}
	return func(ctx context.Context, event json.RawMessage) (any, error) {
		var decoded E
		if err := json.Unmarshal(event, &decoded); err != nil {
			return nil, fmt.Errorf("decode Lambda event: %w", err)
		}
		return handler(ctx, decoded)
	}
}

func routeNotification[E any](handler func(context.Context, E) error) rawHandler {
	if handler == nil {
		return nil
	}
	return routeResponse(func(ctx context.Context, event E) (any, error) {
		return nil, handler(ctx, event)
	})
}

func detectSource(event json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(event)
	if len(trimmed) > 0 && trimmed[0] != '{' && json.Valid(trimmed) {
		return "", nil
	}
	envelope, err := metadataObject(event)
	if err != nil {
		return "", err
	}
	records, hasRecords := envelope["Records"]
	request, hasRequest := envelope["requestContext"]
	_, hasDetailType := envelope["detail-type"]
	if (hasRecords && (hasRequest || hasDetailType)) || (hasRequest && hasDetailType) {
		return "", ErrAmbiguousEvent
	}
	switch {
	case hasRecords:
		return detectRecordSource(records)
	case hasRequest:
		meta, err := metadataObject(request)
		if err != nil {
			return "", err
		}
		version := eventString(envelope["version"])
		if _, websocket := meta["connectionId"]; websocket {
			if version != "" || meta["http"] != nil {
				return "", ErrAmbiguousEvent
			}
			if eventString(meta["connectionId"]) != "" && validWebSocketRoute(eventString(meta["eventType"]), eventString(meta["routeKey"])) {
				return "websocket", nil
			}
			return "", ErrUnknownEvent
		}
		if version == "2.0" {
			httpMeta, err := metadataObject(meta["http"])
			if err == nil && eventString(httpMeta["method"]) != "" {
				return "http-v2", nil
			}
		}
		if (version == "" || version == "1.0") && eventString(envelope["httpMethod"]) != "" &&
			eventString(envelope["path"]) != "" && eventString(meta["apiId"]) != "" && meta["elb"] == nil {
			return "http-v1", nil
		}
	case hasDetailType:
		if eventString(envelope["version"]) == "0" &&
			eventString(envelope["detail-type"]) != "" &&
			eventString(envelope["source"]) != "" &&
			eventString(envelope["id"]) != "" {
			return "eventbridge", nil
		}
	default:
		for key := range envelope {
			switch strings.ToLower(key) {
			case "records", "requestcontext", "detail-type", "eventsource", "httpmethod":
				return "", ErrUnknownEvent
			}
		}
		return "", nil
	}
	return "", ErrUnknownEvent
}

func detectRecordSource(raw json.RawMessage) (string, error) {
	var records []json.RawMessage
	if err := json.Unmarshal(raw, &records); err != nil || len(records) == 0 {
		return "", ErrUnknownEvent
	}
	var source string
	for _, raw := range records {
		record, err := metadataObject(raw)
		if err != nil {
			return "", err
		}
		lower := record["eventSource"]
		upper, hasUpper := record["EventSource"]
		kind := eventString(lower)
		if hasUpper && eventString(upper) == "aws:sns" {
			kind = "aws:sns"
		}
		switch kind {
		case "aws:sns":
			if !hasUpper {
				return "", ErrUnknownEvent
			}
		case "aws:sqs", "aws:dynamodb", "aws:kinesis", "aws:s3":
		default:
			return "", ErrUnknownEvent
		}
		if source != "" && source != kind {
			return "", ErrAmbiguousEvent
		}
		source = kind
	}
	return source, nil
}

func eventString(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return value
}

// Keep exact wire keys and reject duplicates that the typed decoder would fold together.
func metadataObject(raw json.RawMessage) (map[string]json.RawMessage, error) {
	if !json.Valid(raw) {
		return nil, ErrUnknownEvent
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	opening, err := decoder.Token()
	if err != nil || opening != json.Delim('{') {
		return nil, ErrUnknownEvent
	}
	fields := make(map[string]json.RawMessage)
	seen := make(map[string]struct{})
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key := token.(string)
		folded := strings.ToLower(key)
		if _, duplicate := seen[folded]; duplicate {
			return nil, ErrAmbiguousEvent
		}
		seen[folded] = struct{}{}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	return fields, nil
}
