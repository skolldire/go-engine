package lambdaevents

import (
	"context"
	"net/http"
	"net/url"
	"sync/atomic"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/queue"
)

// WebSocketRequest carries one API Gateway WebSocket route invocation.
type WebSocketRequest struct {
	EventType, RouteKey, ConnectionID string
	DomainName, Stage, RequestID      string
	Headers                           http.Header
	Query                             url.Values
	Body                              []byte
}

// WebSocketResponse is the Lambda proxy result for the route.
type WebSocketResponse struct {
	StatusCode int
	Body       string
}

// WebSocket adapts API Gateway WebSocket CONNECT, MESSAGE and DISCONNECT events.
func WebSocket(handler func(context.Context, WebSocketRequest) (WebSocketResponse, error), cfg Config) func(context.Context, events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {
	var seen atomic.Bool
	return func(ctx context.Context, event events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {
		var result events.APIGatewayProxyResponse
		if err := cfg.validate(); err != nil {
			return result, err
		}
		meta := event.RequestContext
		if handler == nil || meta.ConnectionID == "" || !validWebSocketRoute(meta.EventType, meta.RouteKey) {
			return result, invalid("WebSocket API")
		}
		ctx, finish := cfg.invocation(ctx, "websocket", &seen, "http")
		defer finish()
		if err := ctx.Err(); err != nil {
			return result, err
		}
		body, err := gatewayBody(event.Body, event.IsBase64Encoded)
		if err != nil {
			return result, err
		}
		request := WebSocketRequest{
			EventType: meta.EventType, RouteKey: meta.RouteKey, ConnectionID: meta.ConnectionID,
			DomainName: meta.DomainName, Stage: meta.Stage, RequestID: meta.RequestID,
			Headers: gatewayHeaders(event.Headers, event.MultiValueHeaders),
			Query:   gatewayQuery(event.QueryStringParameters, event.MultiValueQueryStringParameters), Body: body,
		}
		err = queue.RunHandler(ctx, request, func(ctx context.Context, request WebSocketRequest) error {
			response, err := handler(ctx, request)
			result.StatusCode, result.Body = response.StatusCode, response.Body
			return err
		})
		if err != nil {
			return events.APIGatewayProxyResponse{}, err
		}
		if result.StatusCode == 0 {
			result.StatusCode = http.StatusOK
		}
		return result, nil
	}
}

func validWebSocketRoute(event, route string) bool {
	switch event {
	case "CONNECT":
		return route == "$connect"
	case "DISCONNECT":
		return route == "$disconnect"
	case "MESSAGE":
		return route != "" && route != "$connect" && route != "$disconnect"
	default:
		return false
	}
}
