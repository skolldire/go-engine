package lambdaevents_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
)

func TestGatewayRESTProxy(t *testing.T) {
	handler := lambdaevents.HTTPV1(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "body" || r.URL.Path != "/orders/a b" || r.PathValue("id") != "a b" ||
			r.Method != http.MethodPost || r.Host != "example.test" || r.RemoteAddr != "192.0.2.1" ||
			strings.Join(r.Header.Values("X-Test"), ",") != "one,two" || strings.Join(r.URL.Query()["tag"], ",") != "one,two" {
			t.Errorf("unexpected REST request: %s %s %v %s", r.Method, r.URL, r.Header, body)
		}
		w.Header().Add("Set-Cookie", "one=1; Secure; HttpOnly; SameSite=Strict")
		w.Header().Add("Set-Cookie", "two=2; Secure; HttpOnly; SameSite=Strict")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte{0xff})
	}), lambdaevents.Config{})
	router := lambdaevents.Router(lambdaevents.Routes{HTTPV1: handler})
	got, err := router(t.Context(), json.RawMessage(`{
		"path":"/orders/a b","httpMethod":"POST","pathParameters":{"id":"a b"},
		"requestContext":{"apiId":"api","identity":{"sourceIp":"192.0.2.1"}},
		"headers":{"host":"example.test","x-test":"ignored"},"multiValueHeaders":{"X-Test":["one","two"]},
		"queryStringParameters":{"tag":"ignored"},"multiValueQueryStringParameters":{"tag":["one","two"]},
		"isBase64Encoded":true,"body":"Ym9keQ=="
	}`))
	if err != nil {
		t.Fatal(err)
	}
	response, ok := got.(events.APIGatewayProxyResponse)
	if !ok || response.StatusCode != http.StatusCreated || !response.IsBase64Encoded || response.Body != "/w==" || len(response.MultiValueHeaders["Set-Cookie"]) != 2 {
		t.Fatalf("unexpected REST response: %#v", got)
	}
}

func TestGatewayWebSocketRoutes(t *testing.T) {
	for _, tc := range []struct{ kind, route string }{
		{"CONNECT", "$connect"}, {"MESSAGE", "subscribe"}, {"DISCONNECT", "$disconnect"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			handler := lambdaevents.WebSocket(func(_ context.Context, event lambdaevents.WebSocketRequest) (lambdaevents.WebSocketResponse, error) {
				if event.ConnectionID != "connection" || event.EventType != tc.kind || event.RouteKey != tc.route || string(event.Body) != "body" {
					t.Errorf("unexpected WebSocket request: %#v", event)
				}
				return lambdaevents.WebSocketResponse{Body: "accepted"}, nil
			}, lambdaevents.Config{})
			router := lambdaevents.Router(lambdaevents.Routes{WebSocket: handler})
			wire, err := json.Marshal(events.APIGatewayWebsocketProxyRequest{
				RequestContext:  events.APIGatewayWebsocketProxyRequestContext{EventType: tc.kind, RouteKey: tc.route, ConnectionID: "connection"},
				IsBase64Encoded: true, Body: "Ym9keQ==",
			})
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			lambdatest.HTTP(router).ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(string(wire))))
			var response events.APIGatewayProxyResponse
			if recorder.Code != 200 || json.Unmarshal(recorder.Body.Bytes(), &response) != nil || response.StatusCode != 200 || response.Body != "accepted" {
				t.Fatalf("unexpected WebSocket response: %d %s", recorder.Code, recorder.Body)
			}
		})
	}
}
