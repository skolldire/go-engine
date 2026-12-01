package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/yaml"
	"github.com/skolldire/go-engine/engine"
)

func TestAssembledOrders(t *testing.T) {
	endpoint, redisAddr := os.Getenv("L17_LOCALSTACK_ENDPOINT"), os.Getenv("L14_REDIS_ADDR")
	if endpoint == "" || redisAddr == "" {
		t.Skip("requires LocalStack SQS and Redis")
	}
	host, portText, err := net.SplitHostPort(redisAddr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	name := fmt.Sprintf("assembled-orders-%d", time.Now().UnixNano())
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	events, err := queue.New(session, queue.Config{Name: name}, queue.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	created, err := events.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := events.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl}); err != nil {
			t.Error(err)
		}
	}()

	text := fmt.Sprintf(`
http:
  enable_operations: false
  router:
    allowed_hosts: [example.com]
  server:
    listen: "127.0.0.1:8080"
sql:
  instances:
    orders:
      path: ":memory:"
redis:
  instances:
    cache:
      host: %q
      port: %d
      tls:
        enabled: false
aws:
  session:
    region: us-east-1
    endpoint: %q
  queue:
    instances:
      orders:
        name: %s
telemetry:
  instances:
    api:
      service_name: assembled-app
`, host, port, endpoint, name)
	file := yaml.DefaultConfig()
	file.Path = "application.yaml"
	source, err := yaml.New(file, yaml.Dependencies{
		Reader: func(context.Context) (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(text)), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		t.Fatal(err)
	}
	var stack engine.Stack
	defer func() {
		if err := stack.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	app, err := open(ctx, snapshot, &stack)
	if err != nil {
		t.Fatal(err)
	}
	put := httptest.NewRecorder()
	app.Handler().ServeHTTP(put, httptest.NewRequest(http.MethodPut, "http://example.com/orders/42", strings.NewReader(`{"sku":"book"}`)))
	if put.Code != http.StatusNoContent || put.Header().Get("X-Request-ID") == "" {
		t.Fatalf("PUT: %d %s", put.Code, put.Body)
	}
	get := httptest.NewRecorder()
	app.Handler().ServeHTTP(get, httptest.NewRequest(http.MethodGet, "http://example.com/orders/42", nil))
	if get.Code != http.StatusOK || get.Body.String() != `{"sku":"book"}` {
		t.Fatalf("GET: %d %s", get.Code, get.Body)
	}

	receive, stop := context.WithCancel(ctx)
	defer stop()
	err = queue.ConsumeJSON(receive, events, func(_ context.Context, msg queue.Message[struct{ ID string }]) error {
		if msg.Body.ID != "42" {
			t.Errorf("unexpected event: %+v", msg)
		}
		stop()
		return nil
	}, queue.DefaultConsumeOptions())
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
