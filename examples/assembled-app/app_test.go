package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/skolldire/go-engine/aws/appconfig"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/eventbridge"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/stepfunctions"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/database/sqlite"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/telemetry/otel"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestAssembledOrders(t *testing.T) {
	endpoint, redisAddr := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT"), os.Getenv("GO_ENGINE_TEST_REDIS_ADDR")
	if endpoint == "" || redisAddr == "" {
		t.Skip("requires AWS Emulator and Redis")
	}
	password := os.Getenv("GO_ENGINE_TEST_REDIS_PASSWORD")
	if password == "" {
		t.Fatal("Redis test password is required")
	}
	host, portText, err := net.SplitHostPort(redisAddr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 155*time.Second)
	defer cancel()
	name := fmt.Sprintf("assembled-orders-%d", time.Now().UnixNano())
	secretName := name + "/redis-password"
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	quoteName := name + "-quote"
	provisionQuote(t, ctx, session, quoteName)
	workflowName := name + "-approval"
	workflowARN := provisionApproval(t, ctx, session, workflowName)
	policy := provisionAppConfig(t, ctx, session, name)
	policy.deploy(t, ctx, `{"require_approval":false}`)
	streamName := name + "-changes"
	provisionOrderStream(t, ctx, session, streamName)
	dynamoTable := name + "-dynamo"
	dynamoStream := provisionDynamoOrders(t, ctx, session, dynamoTable)
	archiveName := name + "-archive"
	archivedOrders := provisionOrderArchive(t, ctx, session, archiveName)
	endpointName := name + "-model"
	provisionPredictionEndpoint(t, ctx, session, endpointName)
	noteAlias := "alias/" + name + "-notes"
	noteCipher := provisionNoteKey(t, ctx, session, noteAlias)
	invoiceBucket := name + "-invoices"
	invoiceArchive := provisionUploadBucket(t, ctx, session, invoiceBucket, "invoices/")
	imageBucket := name + "-images"
	imageArchive := provisionUploadBucket(t, ctx, session, imageBucket, "images/")
	roleBucket := name + "-uploads"
	roleArchive := provisionUploadBucket(t, ctx, session, roleBucket, "")
	uploadRole := provisionUploadRole(t, ctx, session, name+"-uploads", roleBucket)
	queueParameter := "/assembled-app/" + name + "/queue"
	redisParameter := "/assembled-app/" + name + "/redis"
	functionParameter := "/assembled-app/" + name + "/function"
	parameters := ssm.NewFromConfig(session.Raw())
	events, err := queue.New(session, queue.Config{Name: name}, queue.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	created, err := events.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := events.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl})
		return err
	})
	inboxQueueName := name + "-inbox"
	inbound, err := queue.New(session, queue.Config{Name: inboxQueueName}, queue.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	inboxQueue, err := inbound.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(inboxQueueName)})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := inbound.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: inboxQueue.QueueUrl})
		return err
	})
	inboxParameter := "/assembled-app/" + name + "/inbox-queue"
	bus, queueARN, roleARN := provisionDelivery(t, ctx, session, name, aws.ToString(created.QueueUrl), aws.ToString(inboxQueue.QueueUrl))
	eventsInstance, remindersInstance := name+"-events", name+"-reminders"

	dbPath := filepath.Join(t.TempDir(), "remote-orders.db")
	searchEndpoint := provisionOrderSearch(t, ctx, session, "search-"+strconv.FormatInt(time.Now().Unix(), 10))
	storeID := provisionOrderPermissions(t, ctx, session)
	jwksURL, ownerToken, externalToken, nonOwnerToken := orderJWTFixture(t)
	supportBucket := name + "-vectors"
	provisionSupportVectors(t, ctx, session, supportBucket, 3)
	orderEventAPI := provisionOrderEventAPI(t, ctx, session, name)
	voiceBucket, transcriptBucket := name+"-voice", name+"-text"
	voiceAudio := provisionUploadBucket(t, ctx, session, voiceBucket, "")
	voiceTranscripts := provisionUploadBucket(t, ctx, session, transcriptBucket, "")
	text := fmt.Sprintf(`
application:
  sql: orders
  redis: cache
  queue: orders
  inbox_queue: order-inbox
  function: quote
  appconfig: approval-policy
  kinesis: changes
  kms: notes
  textract: invoices
  rekognition: images
  support_llm:
    provider: bedrock
    instance: support
  comprehend: support
  sagemaker: escalation
  firehose: archive
  dynamodbstreams: orders
  workflow: %q
  eventbridge: %q
  scheduler: %q
  telemetry: api
  opensearch: orders-search
  verified_permissions: orders
  s3vectors: support-cases
  order_updates: order-updates
  transcribe: support-voice
  places: delivery-addresses
  delivery_routes: delivery-routes
order_authentication:
  issuer: %q
  audience: %q
  jwks_url: %q
role_upload:
  profile: uploader
  bucket: %q
http:
  operations_router:
    allowed_hosts: [example.com]
  operations_server:
    listen: "127.0.0.1:8081"
  router:
    allowed_hosts: [example.com]
  server:
    listen: "127.0.0.1:8080"
sql:
  instances:
    orders:
      path: %q
redis:
  instances:
    cache:
      port: %d
      password: %q
      tls:
        enabled: false
aws:
  location:
    places:
      instances:
        delivery-addresses:
          countries: [USA]
          max_results: 1
    routes:
      instances:
        delivery-routes:
          travel_mode: Car
          origin:
            latitude: 47.61
            longitude: -122.335
  transcribe:
    instances:
      support-voice:
        language: en-US
        input_bucket: %q
        output_bucket: %q
  appsync:
    events:
      instances:
        order-updates:
          endpoint: %q
  s3vectors:
    instances:
      support-cases:
        bucket: %q
        index: cases
        dimension: 3
  verifiedpermissions:
    instances:
      orders:
        policy_store_id: %q
  opensearch:
    instances:
      orders-search:
        endpoint: %q
        index: orders
  sts:
    instances:
      uploader:
        role_arn: %q
        session_name: orders-upload
        duration: 30m
  session:
    region: us-east-1
    endpoint: %q
  queue:
    instances:
      orders: {}
      order-inbox: {}
  function:
    instances:
      quote:
        max_payload_bytes: 65536
  dynamodbstreams:
    instances:
      orders:
        table: %q
  firehose:
    instances:
      archive:
        stream_name: %q
  sagemaker:
    instances:
      escalation:
        endpoint_name: %q
  comprehend:
    instances:
      support:
        language: en
  bedrock:
    instances:
      support:
        model_id: amazon.nova-lite-v1:0
  rekognition:
    instances:
      images:
        bucket: %q
  textract:
    instances:
      invoices:
        bucket: %q
  kms:
    instances:
      notes:
        alias: %q
  kinesis:
    instances:
      changes:
        name: %q
  appconfig:
    instances:
      approval-policy:
        application: %q
        environment: %q
        profile: %q
  stepfunctions:
    instances:
      %s:
        state_machine_arn: %q
  eventbridge:
    instances:
      %s:
        bus: %q
        source: assembled-app.orders
  scheduler:
    instances:
      %s:
        queue_arn: %q
        role_arn: %q
telemetry:
  instances:
    api:
      service_name: assembled-app
parameter_store:
  queue: %q
  inbox_queue: %q
  redis_host: %q
  function: %q
`, workflowName, eventsInstance, remindersInstance, testOrderIssuer, testOrderAudience, jwksURL, roleBucket, dbPath, port, "${secret:"+secretName+"}", voiceBucket, transcriptBucket, "http://"+orderEventAPI.httpHost, supportBucket, storeID, searchEndpoint, uploadRole, endpoint, dynamoTable, archiveName, endpointName, imageBucket, invoiceBucket, noteAlias, streamName, aws.ToString(policy.application), aws.ToString(policy.environment), aws.ToString(policy.profile), workflowName, workflowARN,
		eventsInstance, bus, remindersInstance, queueARN, roleARN, queueParameter, inboxParameter, redisParameter, functionParameter)
	if ollama := os.Getenv("GO_ENGINE_TEST_OLLAMA_ENDPOINT"); ollama != "" {
		t.Log("using Ollama for support classification")
		model := os.Getenv("GO_ENGINE_TEST_OLLAMA_MODEL")
		if model == "" {
			t.Fatal("set GO_ENGINE_TEST_OLLAMA_MODEL to the installed model")
		}
		text = strings.Replace(text, "    provider: bedrock", "    provider: openai", 1)
		text += fmt.Sprintf("\nllm:\n  openai:\n    instances:\n      support:\n        endpoint: %q\n        model: %q\n", ollama, model)
	}
	file := viper.DefaultConfig()
	file.Files = []string{"application.yaml"}
	source, err := viper.New(file, viper.Dependencies{FS: fstest.MapFS{"application.yaml": {Data: []byte(text)}}})
	if err != nil {
		t.Fatal(err)
	}
	var stack engine.Stack
	defer func() {
		if err := stack.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	spans := tracetest.NewSpanRecorder()
	if _, err := open(ctx, source, &stack, otel.Dependencies{}); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("expected missing SSM parameter, got %v", err)
	}
	putParameter := func(parameter, value string) {
		t.Helper()
		if _, err := parameters.PutParameter(ctx, &ssm.PutParameterInput{
			Name: aws.String(parameter), Type: ssmtypes.ParameterTypeString, Value: aws.String(value), Overwrite: aws.Bool(true),
		}); err != nil {
			t.Fatal(err)
		}
	}
	putParameter(queueParameter, name)
	putParameter(inboxParameter, inboxQueueName)
	putParameter(redisParameter, host)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, parameter := range []string{queueParameter, inboxParameter, redisParameter, functionParameter} {
			if _, err := parameters.DeleteParameter(ctx, &ssm.DeleteParameterInput{Name: aws.String(parameter)}); err != nil {
				t.Error(err)
			}
		}
	})
	putParameter(functionParameter, quoteName)
	if _, err := open(ctx, source, &stack, otel.Dependencies{}); !errors.Is(err, core.ErrNotFound) || !strings.Contains(err.Error(), "redis.instances.cache.password") {
		t.Fatalf("expected missing Redis secret, got %v", err)
	}
	secretService := secretsmanager.NewFromConfig(session.Raw())
	if _, err := secretService.CreateSecret(ctx, &secretsmanager.CreateSecretInput{
		Name: aws.String(secretName), SecretString: aws.String(password),
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := secretService.DeleteSecret(ctx, &secretsmanager.DeleteSecretInput{
			SecretId: aws.String(secretName), ForceDeleteWithoutRecovery: aws.Bool(true),
		}); err != nil {
			t.Error(err)
		}
	})
	putParameter(functionParameter, "invalid/name")
	var invalidParameter *config.ConfigError
	if _, err := open(ctx, source, &stack, otel.Dependencies{}); !errors.As(err, &invalidParameter) || invalidParameter.Field != "lambda.name" {
		t.Fatalf("expected invalid SSM function parameter, got %v", err)
	}
	putParameter(functionParameter, quoteName)
	app, err := open(ctx, source, &stack, otel.Dependencies{TraceProcessor: spans})
	if err != nil {
		t.Fatal(err)
	}
	api, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	operations, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		if closeErr := api.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		t.Fatal(err)
	}
	serverCtx, stopServer := context.WithCancel(ctx)
	served := make(chan error, 1)
	go func() { served <- app.RunListeners(serverCtx, api, operations) }()
	defer func() {
		stopServer()
		if err := <-served; err != nil {
			t.Error(err)
		}
	}()
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	httpClient := &http.Client{Transport: transport}
	checkOrderStream(t, ctx, httpClient, api.Addr().String(), app.stream.client)
	doAs := func(token, addr, method, path, body string, key ...string) (int, http.Header, string) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, "http://"+addr+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "example.com"
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if len(key) == 1 {
			req.Header.Set("Idempotency-Key", key[0])
		}
		res, err := httpClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		content, readErr := io.ReadAll(res.Body)
		if err := errors.Join(readErr, res.Body.Close()); err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, res.Header, string(content)
	}
	do := func(addr, method, path, body string, key ...string) (int, http.Header, string) {
		return doAs(ownerToken, addr, method, path, body, key...)
	}
	checkDeliveryPlaces(t, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkDeliveryEstimate(t, ctx, session, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkRoleUpload(t, ctx, roleArchive, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkSupportPrediction(t, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkSupportSentiment(t, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkSupportClassification(t, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkImageUpload(t, ctx, imageArchive, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkInvoiceUpload(t, ctx, invoiceArchive, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	for _, payload := range []string{
		`{"sku":"book","quantity":0}`,
		`{"sku":"book","quantity":2,"unexpected":true}`,
		`{"sku":"book","quantity":2}{}`,
	} {
		if status, _, _ := do(api.Addr().String(), http.MethodPut, "/orders/invalid", payload); status != http.StatusBadRequest {
			t.Fatalf("invalid PUT: %d", status)
		}
		if status, _, _ := do(api.Addr().String(), http.MethodPost, "/orders/quote", payload); status != http.StatusBadRequest {
			t.Fatalf("invalid quote: %d", status)
		}
		if status, _, _ := do(api.Addr().String(), http.MethodPost, approvalsPath, payload); status != http.StatusBadRequest {
			t.Fatalf("invalid approval: %d", status)
		}
	}
	for _, test := range []struct{ input, want string }{
		{`{"sku":"book","quantity":2}`, "{\"total_cents\":1450}\n"},
		{`{"sku":"book","quantity":3}`, "{\"total_cents\":2175}\n"},
	} {
		status, _, body := do(api.Addr().String(), http.MethodPost, "/orders/quote", test.input)
		if status != http.StatusOK || body != test.want {
			t.Fatalf("quote: %d %s, want %s", status, body, test.want)
		}
	}
	const approvalRequest = `{"sku":"book","quantity":3}`
	var skipped approvalResult
	code, header, body := do(api.Addr().String(), http.MethodPost, approvalsPath, approvalRequest)
	if err := json.Unmarshal([]byte(body), &skipped); err != nil || code != http.StatusOK || header.Get("Location") != "" ||
		skipped != (approvalResult{SKU: "book", Quantity: 3, Approved: true}) {
		t.Fatalf("approval disabled: %d %s, location %q, error %v", code, body, header.Get("Location"), err)
	}
	policy.deploy(t, ctx, `{"require_approval":true}`)
	for {
		current, err := app.policy.Current()
		if err != nil {
			t.Fatal(err)
		}
		if *current.RequireApproval {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("valid AppConfig update never applied: %v", app.policy.LastError())
		case <-time.After(200 * time.Millisecond):
		}
	}
	approvalCode, approvalHeader, approvalBody := do(api.Addr().String(), http.MethodPost, approvalsPath, approvalRequest)
	var started struct {
		ExecutionID stepfunctions.ExecutionID `json:"execution_id"`
	}
	location := approvalHeader.Get("Location")
	if err := json.Unmarshal([]byte(approvalBody), &started); err != nil || approvalCode != http.StatusAccepted ||
		started.ExecutionID == "" || !strings.Contains(string(started.ExecutionID), ":execution:"+workflowName+":") ||
		!strings.HasPrefix(location, approvalsPath+"/") {
		t.Fatalf("start approval: %d %s, location %q, error %v", approvalCode, approvalBody, location, err)
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		code, _, body := do(api.Addr().String(), http.MethodGet, location, "")
		if code == http.StatusOK {
			var state approvalStatus
			if err := json.Unmarshal([]byte(body), &state); err != nil {
				t.Fatal(err)
			}
			if state.Status == stepfunctions.Succeeded {
				if state.Result == nil || *state.Result != (approvalResult{SKU: "book", Quantity: 3, Approved: true}) {
					t.Fatalf("unexpected approval result: %s", body)
				}
				break
			}
			if state.Status != stepfunctions.Running || state.Result != nil {
				t.Fatalf("unexpected approval state: %s", body)
			}
		} else if code != http.StatusNotFound {
			t.Fatalf("describe approval: %d %s", code, body)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	policy.deploy(t, ctx, `{"require_approval":"false"}`)
	for !errors.Is(app.policy.LastError(), appconfig.ErrInvalidPayload) {
		select {
		case <-ctx.Done():
			t.Fatalf("invalid AppConfig update never observed: %v", app.policy.LastError())
		case <-time.After(200 * time.Millisecond):
		}
	}
	if code, header, body := do(api.Addr().String(), http.MethodPost, approvalsPath, approvalRequest); code != http.StatusAccepted || header.Get("Location") == "" {
		t.Fatalf("invalid update changed approval behavior: %d %s", code, body)
	}
	sqliteConfig := sqlite.DefaultConfig()
	sqliteConfig.Path = dbPath
	inspection, err := sqlite.Open(ctx, sqliteConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := inspection.Close(); err != nil {
			t.Error(err)
		}
	})
	db := inspection.DB()
	checkDynamoProjection(t, ctx, db, dynamoStream, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	checkOrderNotes(t, ctx, db, noteCipher, func(method, path, payload string) (int, http.Header, string) {
		return do(api.Addr().String(), method, path, payload)
	})
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_outbox_fixture BEFORE INSERT ON outbox
		WHEN NEW.event_key = CAST('outbox-failure' AS BLOB) AND NEW.topic = CAST('realtime.order.saved' AS BLOB)
		BEGIN SELECT RAISE(ABORT, 'fixture outbox write failure'); END`); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := do(api.Addr().String(), http.MethodPut, "/orders/outbox-failure", `{"sku":"book","quantity":2}`, "rolled-back"); code != http.StatusServiceUnavailable {
		t.Fatalf("expected rollback on outbox failure, HTTP %d", code)
	}
	if code, _, _ := do(api.Addr().String(), http.MethodGet, "/orders/outbox-failure", ""); code != http.StatusNotFound {
		t.Fatalf("failed order became visible: HTTP %d", code)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox").Scan(&count); err != nil || count != 0 {
		t.Fatalf("outbox after rollback: count=%d err=%v", count, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM idempotency_keys").Scan(&count); err != nil || count != 0 {
		t.Fatalf("idempotency after rollback: count=%d err=%v", count, err)
	}
	const putKey, originalOrder = "save-order-42", `{"sku":"book","quantity":2}`
	status, header, body := do(api.Addr().String(), http.MethodPut, "/orders/42", originalOrder, putKey)
	if status != http.StatusNoContent || header.Get("X-Request-ID") == "" {
		t.Fatalf("PUT: %d %s", status, body)
	}
	if code, _, replay := do(api.Addr().String(), http.MethodPut, "/orders/42", originalOrder, putKey); code != status || replay != body {
		t.Fatalf("PUT replay: %d %q, expected %d %q", code, replay, status, body)
	}
	if code, _, conflict := do(api.Addr().String(), http.MethodPut, "/orders/42", `{"sku":"book","quantity":3}`, putKey); code != http.StatusConflict {
		t.Fatalf("PUT conflict: %d %q", code, conflict)
	}
	var storedResponse string
	if err := db.QueryRowContext(ctx, "SELECT response FROM idempotency_keys WHERE request_key=? AND state='completed'", []byte(putKey)).Scan(&storedResponse); err != nil || storedResponse != strconv.Itoa(status) {
		t.Fatalf("stored PUT response: %q %v", storedResponse, err)
	}
	if status, _, body := do(api.Addr().String(), http.MethodGet, "/orders/42", ""); status != http.StatusOK || body != `{"sku":"book","quantity":2}` {
		t.Fatalf("GET: %d %s", status, body)
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("SQLite path from local YAML: %v", err)
	}
	if status, _, _ := do(api.Addr().String(), http.MethodGet, "/orders/invalid", ""); status != http.StatusNotFound {
		t.Fatalf("invalid order was persisted: %d", status)
	}
	if status, _, body := do(operations.Addr().String(), http.MethodGet, "/ready", ""); status != http.StatusOK {
		t.Fatalf("readiness: %d %s", status, body)
	}
	if len(spans.Ended()) == 0 {
		t.Fatal("HTTP requests did not produce spans")
	}

	publishedOrder, _ := receiveDelivery[eventbridge.Envelope[orderSaved]](t, ctx, events)
	saved := publishedOrder.Detail
	if publishedOrder.DetailType != orderSavedType || publishedOrder.Source != "assembled-app.orders" || saved.EventID == "" ||
		saved.ID != "42" || saved.Order != (orderInput{SKU: "book", Quantity: 2}) {
		t.Fatalf("unexpected outbox delivery: %+v", publishedOrder)
	}
	checkArchivedOrder(t, ctx, archivedOrders, saved)
	for {
		var applied int
		err := db.QueryRowContext(ctx, "SELECT applied FROM order_projection WHERE order_id=?", saved.ID).Scan(&applied)
		if err == nil {
			break
		}
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	waitForEmptyInbox(t, ctx, inbound.Raw(), inboxQueue.QueueUrl)
	parent := trace.SpanContextFromContext(orderTrace.Extract(ctx, saved.Trace))
	if !parent.IsValid() {
		t.Fatal("published order has no valid trace context")
	}
	var httpSpan, consumerSpan bool
	for _, span := range spans.Ended() {
		if span.SpanContext().TraceID() != parent.TraceID() {
			continue
		}
		if span.SpanKind() == trace.SpanKindServer && span.SpanContext().SpanID() == parent.SpanID() {
			httpSpan = true
		}
		if span.Name() == "order.projection" && span.Parent().SpanID() == parent.SpanID() {
			consumerSpan = true
		}
	}
	if !httpSpan || !consumerSpan {
		t.Fatalf("trace continuity: HTTP parent=%v inbox child=%v", httpSpan, consumerSpan)
	}

	assertProjection(t, ctx, db, saved)
	publishedOrder.ID = "fixture-redelivery"
	if id, err := queue.SendJSON(ctx, inbound, publishedOrder, nil); err != nil || id == "" {
		t.Fatalf("replay of original event failed: %q %v", id, err)
	}
	waitForEmptyInbox(t, ctx, inbound.Raw(), inboxQueue.QueueUrl)
	assertProjection(t, ctx, db, saved)
	for {
		var state string
		row := db.QueryRowContext(ctx, "SELECT state FROM outbox WHERE event_id=?", []byte(saved.EventID))
		if err := row.Scan(&state); err != nil {
			t.Fatal(err)
		}
		if state == "acked" {
			break
		}
		if state != "pending" {
			t.Fatalf("unexpected outbox state: %s", state)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox").Scan(&count); err != nil || count != 4 {
		t.Fatalf("outbox after replay and conflict: count=%d err=%v", count, err)
	}
	address := api.Addr().String()
	if code, _, _ := do(address, http.MethodPost, orderEventsPath, `{"sku":"event","quantity":0}`); code != http.StatusBadRequest {
		t.Fatalf("invalid event: HTTP %d", code)
	}
	code, _, published := do(address, http.MethodPost, orderEventsPath, `{"sku":"event","quantity":7}`)
	var accepted struct {
		EventID string `json:"event_id"`
	}
	if err := json.Unmarshal([]byte(published), &accepted); err != nil || code != http.StatusAccepted || accepted.EventID == "" {
		t.Fatalf("publish event: %d %s (%v)", code, published, err)
	}
	event, _ := receiveDelivery[eventbridge.Envelope[orderInput]](t, ctx, events)
	if event.ID != accepted.EventID || event.DetailType != orderEventType || event.Source != "assembled-app.orders" ||
		event.Detail != (orderInput{SKU: "event", Quantity: 7}) {
		t.Fatalf("unexpected EventBridge delivery: %+v", event)
	}

	when := time.Now().UTC().Truncate(time.Second).Add(5 * time.Second)
	request := reminderRequest{Name: name + "-remind", When: when, Order: orderInput{SKU: "reminder", Quantity: 9}}
	invalid := request
	invalid.Order.Quantity = 0
	bytes, err := json.Marshal(invalid)
	if err != nil {
		t.Fatal(err)
	}
	if code, _, _ := do(address, http.MethodPost, orderRemindersPath, string(bytes)); code != http.StatusBadRequest {
		t.Fatalf("invalid reminder: HTTP %d", code)
	}
	bytes, err = json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	code, _, scheduled := do(address, http.MethodPost, orderRemindersPath, string(bytes))
	var reminder struct {
		ScheduleID string `json:"schedule_id"`
	}
	if err := json.Unmarshal([]byte(scheduled), &reminder); err != nil || code != http.StatusAccepted || reminder.ScheduleID != request.Name {
		t.Fatalf("schedule reminder: %d %s (%v)", code, scheduled, err)
	}
	got, arrived := receiveDelivery[orderInput](t, ctx, events)
	if got != request.Order || arrived.Before(when) {
		t.Fatalf("unexpected Scheduler delivery: %+v at %s, due %s", got, arrived, when)
	}
	checkOrderAccess(t, func(token, method, path, payload string) (int, http.Header, string) {
		return doAs(token, address, method, path, payload)
	}, ownerToken, externalToken, nonOwnerToken)
	checkOrderNotifications(t, ctx, orderEventAPI, func(method, path, payload string) (int, http.Header, string) {
		return do(address, method, path, payload)
	})
	checkSupportTranscription(t, ctx, session, voiceAudio, voiceTranscripts, func(method, path, payload string) (int, http.Header, string) {
		return do(address, method, path, payload)
	})
	checkSupportVectors(t, func(method, path, payload string) (int, http.Header, string) {
		return do(address, method, path, payload)
	})
	checkOrderSearch(t, ctx, func(method, path, payload string) (int, http.Header, string) {
		return do(address, method, path, payload)
	})
	t.Run("shared tenant quota", func(t *testing.T) {
		policy.deploy(t, ctx, `{"require_approval":true}`)
		yaml := text + fmt.Sprintf("\norder_rate_limit:\n  namespace: %q\n  refill_interval: 1h\n  burst: 2\n", name)
		limitedSource, err := viper.New(file, viper.Dependencies{FS: fstest.MapFS{"application.yaml": {Data: []byte(yaml)}}})
		if err != nil {
			t.Fatal(err)
		}
		servers := make([]*httptest.Server, 2)
		for i := range servers {
			resources := new(engine.Stack)
			t.Cleanup(func() {
				cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := resources.Close(cleanup); err != nil {
					t.Error(err)
				}
			})
			replica, err := open(ctx, limitedSource, resources, otel.Dependencies{})
			if err != nil {
				t.Fatal(err)
			}
			servers[i] = httptest.NewServer(replica.http.Handler())
			t.Cleanup(servers[i].Close)
		}
		for _, call := range []struct {
			replica                   int
			token, method, path, body string
			status                    int
		}{
			{0, "", http.MethodGet, "/orders/42", "", http.StatusUnauthorized},
			{0, ownerToken, http.MethodGet, "/orders/42", "", http.StatusOK},
			{1, ownerToken, http.MethodGet, "/orders/42", "", http.StatusOK},
			{0, nonOwnerToken, http.MethodGet, "/orders/42", "", http.StatusTooManyRequests},
			{1, ownerToken, http.MethodGet, "/orders/42", "", http.StatusTooManyRequests},
			{1, externalToken, http.MethodPut, "/orders/tenant-quota", `{"sku":"book","quantity":2}`, http.StatusNoContent},
			{0, externalToken, http.MethodGet, "/orders/tenant-quota", "", http.StatusOK},
			{1, externalToken, http.MethodGet, "/orders/tenant-quota", "", http.StatusTooManyRequests},
		} {
			code, headers, body := doAs(call.token, servers[call.replica].Listener.Addr().String(), call.method, call.path, call.body)
			if code != call.status {
				t.Fatalf("replica %d %s %s: HTTP %d, want %d: %s", call.replica, call.method, call.path, code, call.status, body)
			}
			if code == http.StatusTooManyRequests {
				retry, err := strconv.Atoi(headers.Get("Retry-After"))
				if err != nil || retry < 1 || retry > 3600 {
					t.Fatalf("invalid Retry-After %q", headers.Get("Retry-After"))
				}
			}
		}
	})

}

func receiveDelivery[T any](t *testing.T, ctx context.Context, events queue.Queue) (T, time.Time) {
	t.Helper()
	receive, stop := context.WithCancel(ctx)
	defer stop()
	var value T
	var arrived time.Time
	opts := queue.DefaultConsumeOptions()
	opts.Poll = time.Second
	err := queue.ConsumeJSON(receive, events, func(_ context.Context, message queue.Message[T]) error {
		value, arrived = message.Body, time.Now()
		stop()
		return nil
	}, opts)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	return value, arrived
}

func TestShippedApplicationSettings(t *testing.T) {
	source, err := localSettings("application.yaml")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{
		Sources: []config.Source{source},
		Resolver: testResolver(func(_ context.Context, reference string) (string, error) {
			if reference != "secret:assembled-app/redis-password" {
				t.Fatalf("unexpected reference %q", reference)
			}
			return "fixture", nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"sql.instances.orders.path", "http.server.listen", "telemetry.instances.api.service_name", "parameter_store.queue", "parameter_store.redis_host", "parameter_store.function", "application.workflow", "application.appconfig", "application.kinesis", "application.kms", "application.textract", "application.rekognition", "aws.rekognition.instances.images.bucket", "application.support_llm.provider", "application.support_llm.instance", "application.comprehend", "application.sagemaker", "application.firehose", "application.dynamodbstreams", "aws.dynamodbstreams.instances.orders.table", "aws.firehose.instances.order-archive.stream_name", "aws.sagemaker.instances.escalation.endpoint_name", "aws.comprehend.instances.support.language", "aws.bedrock.instances.support.model_id", "aws.textract.instances.invoices.bucket", "aws.kms.instances.order-notes.alias", "aws.kinesis.instances.order-changes.name", "aws.appconfig.instances.approval-policy.profile", "aws.stepfunctions.instances.order-approval.state_machine_arn",
		"application.eventbridge", "aws.eventbridge.instances.order-events.bus", "application.scheduler", "aws.scheduler.instances.order-reminders.queue_arn",
		"application.inbox_queue", "parameter_store.inbox_queue"} {
		if !snapshot.Has(field) {
			t.Errorf("missing local field %s", field)
		}
	}
	for _, field := range []string{"aws.queue.instances.orders.name", "redis.instances.cache.host", "lambda.name"} {
		if snapshot.Has(field) {
			t.Errorf("%s belongs in Parameter Store", field)
		}
	}
}

func waitForEmptyInbox(t *testing.T, ctx context.Context, client *sqs.Client, url *string) {
	t.Helper()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	names := []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameApproximateNumberOfMessages, sqstypes.QueueAttributeNameApproximateNumberOfMessagesNotVisible}
	for {
		out, err := client.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{QueueUrl: url, AttributeNames: names})
		if err != nil {
			t.Fatal(err)
		}
		if out.Attributes[string(names[0])] == "0" && out.Attributes[string(names[1])] == "0" {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
}

type testResolver func(context.Context, string) (string, error)

func (r testResolver) Resolve(ctx context.Context, reference string) (string, error) {
	return r(ctx, reference)
}
