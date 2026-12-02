package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/appsync"
	"github.com/aws/aws-sdk-go-v2/service/appsync/types"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/skolldire/go-engine/aws/core"
)

type eventAPIFixture struct{ httpHost, realtimeHost, key string }

func provisionOrderEventAPI(t *testing.T, ctx context.Context, session *core.Session, name string) eventAPIFixture {
	t.Helper()
	service := sdk.NewFromConfig(session.Raw())
	keyModes := []types.AuthMode{{AuthType: types.AuthenticationTypeApiKey}}
	api, err := service.CreateApi(ctx, &sdk.CreateApiInput{Name: aws.String(name), EventConfig: &types.EventConfig{
		AuthProviders:       []types.AuthProvider{{AuthType: types.AuthenticationTypeApiKey}, {AuthType: types.AuthenticationTypeAwsIam}},
		ConnectionAuthModes: keyModes, DefaultSubscribeAuthModes: keyModes,
		DefaultPublishAuthModes: []types.AuthMode{{AuthType: types.AuthenticationTypeAwsIam}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	id := api.Api.ApiId
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := service.DeleteApi(ctx, &sdk.DeleteApiInput{ApiId: id})
		return err
	})
	if _, err := service.CreateChannelNamespace(ctx, &sdk.CreateChannelNamespaceInput{ApiId: id, Name: aws.String("orders")}); err != nil {
		t.Fatal(err)
	}
	key, err := service.CreateApiKey(ctx, &sdk.CreateApiKeyInput{ApiId: id})
	if err != nil {
		t.Fatal(err)
	}
	return eventAPIFixture{api.Api.Dns["HTTP"], api.Api.Dns["REALTIME"], aws.ToString(key.ApiKey.Id)}
}

type eventFrame struct{ Type, ID, Event string }

func readEventFrame(t *testing.T, ctx context.Context, socket *websocket.Conn) eventFrame {
	t.Helper()
	deadline, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	for {
		var frame eventFrame
		if err := wsjson.Read(deadline, socket, &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Type != "ka" {
			return frame
		}
	}
}

func (f eventAPIFixture) subscribe(t *testing.T, ctx context.Context, id string) *websocket.Conn {
	t.Helper()
	auth := map[string]string{"host": f.httpHost, "x-api-key": f.key}
	authJSON, err := json.Marshal(auth)
	if err != nil {
		t.Fatal(err)
	}
	deadline, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	socket, response, err := websocket.Dial(deadline, "ws://"+f.realtimeHost+"/event/realtime", &websocket.DialOptions{
		Subprotocols: []string{"aws-appsync-event-ws", "header-" + base64.RawURLEncoding.EncodeToString(authJSON)},
	})
	if err != nil {
		if response != nil {
			t.Fatalf("event WebSocket HTTP %d: %v", response.StatusCode, err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.CloseNow() })
	if err := wsjson.Write(deadline, socket, map[string]string{"type": "connection_init"}); err != nil {
		t.Fatal(err)
	}
	if frame := readEventFrame(t, deadline, socket); frame.Type != "connection_ack" {
		t.Fatalf("expected connection ack, got %s", frame.Type)
	}
	if err := wsjson.Write(deadline, socket, map[string]any{"type": "subscribe", "id": id, "channel": orderChannel(id), "authorization": auth}); err != nil {
		t.Fatal(err)
	}
	if frame := readEventFrame(t, deadline, socket); frame.Type != "subscribe_success" || frame.ID != id {
		t.Fatalf("expected subscription ack %s, got %s %s", id, frame.Type, frame.ID)
	}
	return socket
}

func checkOrderNotifications(t *testing.T, ctx context.Context, fixture eventAPIFixture, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	first := fixture.subscribe(t, ctx, "live-first")
	second := fixture.subscribe(t, ctx, "live-second")
	put := func(id, body string) {
		t.Helper()
		status, _, message := request(http.MethodPut, "/orders/"+id, body)
		if status != http.StatusNoContent {
			t.Fatalf("put %s: HTTP %d %s", id, status, message)
		}
	}
	expect := func(socket *websocket.Conn, id string, expected orderInput) {
		t.Helper()
		frame := readEventFrame(t, ctx, socket)
		var event orderSavedEnvelope
		if err := json.Unmarshal([]byte(frame.Event), &event); frame.Type != "data" || frame.ID != id || err != nil ||
			event.Type != orderSavedType || event.Detail.EventID == "" || event.Detail.ID != id || event.Detail.Order != expected {
			t.Fatalf("unexpected frame for %s: %+v, decoded %+v (%v)", id, frame, event, err)
		}
	}
	// Read each socket's next frame after publishing to both channels. A
	// cross-channel broadcast would be queued ahead of the expected frame.
	put("live-first", `{"sku":"coffee","quantity":1}`)
	expect(first, "live-first", orderInput{SKU: "coffee", Quantity: 1})
	put("live-second", `{"sku":"tea","quantity":2}`)
	expect(second, "live-second", orderInput{SKU: "tea", Quantity: 2})
	put("live-first", `{"sku":"coffee","quantity":3}`)
	expect(first, "live-first", orderInput{SKU: "coffee", Quantity: 3})
}
