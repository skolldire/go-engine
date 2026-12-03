// Command assembled-app demonstrates the builder with an orders service.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/skolldire/go-engine/aws/appconfig"
	"github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/firehose"
	"github.com/skolldire/go-engine/aws/function"
	"github.com/skolldire/go-engine/aws/opensearch"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/sagemaker"
	"github.com/skolldire/go-engine/aws/secretsmanager"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/atomic"
	redis "github.com/skolldire/go-engine/database/redis/native"
	"github.com/skolldire/go-engine/engine"
	policyprovider "github.com/skolldire/go-engine/engine/providers/aws/appconfig"
	supportprovider "github.com/skolldire/go-engine/engine/providers/aws/bedrock"
	sentimentprovider "github.com/skolldire/go-engine/engine/providers/aws/comprehend"
	changeprovider "github.com/skolldire/go-engine/engine/providers/aws/dynamodbstreams"
	cacheprovider "github.com/skolldire/go-engine/engine/providers/aws/elasticache"
	archiveprovider "github.com/skolldire/go-engine/engine/providers/aws/firehose"
	functionprovider "github.com/skolldire/go-engine/engine/providers/aws/function"
	streamprovider "github.com/skolldire/go-engine/engine/providers/aws/kinesis"
	kmsprovider "github.com/skolldire/go-engine/engine/providers/aws/kms"
	searchprovider "github.com/skolldire/go-engine/engine/providers/aws/opensearch"
	queueprovider "github.com/skolldire/go-engine/engine/providers/aws/queue"
	imageprovider "github.com/skolldire/go-engine/engine/providers/aws/rekognition"
	predictionprovider "github.com/skolldire/go-engine/engine/providers/aws/sagemaker"
	invoiceprovider "github.com/skolldire/go-engine/engine/providers/aws/textract"
	sqlprovider "github.com/skolldire/go-engine/engine/providers/sqlite"
	"github.com/skolldire/go-engine/idempotency"
	idempotencysqlite "github.com/skolldire/go-engine/idempotency/sqlite"
	inboxsqlite "github.com/skolldire/go-engine/inbox/sqlite"
	outboxsqlite "github.com/skolldire/go-engine/outbox/sqlite"
	awspreset "github.com/skolldire/go-engine/presets/aws"
	"github.com/skolldire/go-engine/presets/full"
	"github.com/skolldire/go-engine/presets/httpapi"
	redislimit "github.com/skolldire/go-engine/ratelimit/redis"
	"github.com/skolldire/go-engine/router"
	"github.com/skolldire/go-engine/telemetry/otel"
	"github.com/skolldire/go-engine/validation"
	"github.com/skolldire/go-engine/validation/playground"
)

func open(ctx context.Context, local config.Source, stack *engine.Stack, telemetry otel.Dependencies) (*application, error) {
	document, err := local.Load(ctx)
	if err != nil {
		return nil, err
	}
	local = settingsDocument(document)
	awsSettings, _ := document["aws"].(map[string]any)
	bootstrap, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{settingsDocument{
		"application": document["application"], "parameter_store": document["parameter_store"],
		"aws": map[string]any{"session": awsSettings["session"]},
	}}})
	if err != nil {
		return nil, err
	}
	validator, err := playground.New(validation.DefaultConfig(), validation.Dependencies{})
	if err != nil {
		return nil, err
	}
	cfg, err := applicationConfig(ctx, bootstrap, validator)
	if err != nil {
		return nil, err
	}
	session, err := awspreset.Load(ctx, bootstrap, awspreset.DefaultConfig())
	if err != nil {
		return nil, err
	}
	decorated, err := withParameters(local, bootstrap, cfg, session)
	if err != nil {
		return nil, err
	}
	secretStore, err := secretsmanager.New(session, secretsmanager.DefaultConfig(), secretsmanager.Dependencies{})
	if err != nil {
		return nil, err
	}
	settings, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{decorated}, Resolver: secretStore})
	if err != nil {
		return nil, err
	}
	if err := decodeHTTP(settings, &cfg.HTTP); err != nil {
		return nil, err
	}
	quota, err := decodeTenantRateLimit(settings, cfg.VerifiedPermissions != "")
	if err != nil {
		return nil, err
	}
	name, err := selectedFunction(settings)
	if err != nil {
		return nil, err
	}
	pricing, err := functionprovider.Open(ctx, settings, session, functionprovider.Config{Instance: cfg.Function}, function.Dependencies{})
	if err != nil {
		return nil, err
	}
	workflow, err := openWorkflow(settings, session, cfg.Workflow)
	if err != nil {
		return nil, err
	}
	policy, err := policyprovider.Open(ctx, settings, session, policyprovider.Config{Instance: cfg.AppConfig},
		appconfig.Dependencies[approvalPolicy]{Validate: validateApprovalPolicy})
	if err != nil {
		return nil, err
	}
	streamClient, err := streamprovider.Open(ctx, settings, session, streamprovider.Config{Instance: cfg.Kinesis})
	if err != nil {
		return nil, err
	}
	stream := orderStream{client: streamClient, projection: make(map[string]orderInput), validator: validator}
	noteKey, err := kmsprovider.Open(ctx, settings, session, kmsprovider.Config{Instance: cfg.KMS})
	if err != nil {
		return nil, err
	}
	analyzer, err := invoiceprovider.Open(ctx, settings, session, invoiceprovider.Config{Instance: cfg.Textract})
	if err != nil {
		return nil, err
	}
	archive, err := storage.New(session, storage.Config{Bucket: analyzer.Bucket(), MaxObjectBytes: invoiceMaxBytes}, storage.Dependencies{})
	if err != nil {
		return nil, err
	}
	invoices := invoiceUpload{archive: archive, analyzer: analyzer}
	imageDetector, err := imageprovider.Open(ctx, settings, session, imageprovider.Config{Instance: cfg.Rekognition})
	if err != nil {
		return nil, err
	}
	imageArchive, err := storage.New(session, storage.Config{Bucket: imageDetector.Bucket(), MaxObjectBytes: imageMaxBytes}, storage.Dependencies{})
	if err != nil {
		return nil, err
	}
	images := imageUpload{archive: imageArchive, detector: imageDetector}
	sentiment, err := sentimentprovider.Open(ctx, settings, session, sentimentprovider.Config{Instance: cfg.Comprehend})
	if err != nil {
		return nil, err
	}
	supportSentiment := sentimentRoute(validator, sentiment.DetectSentiment)
	modelEndpoint, err := predictionprovider.Open(ctx, settings, session, predictionprovider.Config{Instance: cfg.SageMaker})
	if err != nil {
		return nil, err
	}
	predictions := predictionRoute(validator, func(ctx context.Context, input predictionInput) (predictionResult, error) {
		return sagemaker.InvokeJSON[predictionInput, predictionResult](ctx, modelEndpoint, input)
	})
	supportModel, err := supportprovider.Open(ctx, settings, session, supportprovider.Config{Instance: cfg.Bedrock})
	if err != nil {
		return nil, err
	}
	support := supportRoute(validator, func(ctx context.Context, message string) (supportClassification, error) {
		return bedrock.ConverseJSON(ctx, supportModel, bedrock.Request[supportClassification]{
			System: supportInstructions, Prompt: message, Schema: []byte(supportSchema), Validate: validateSupportClassification,
		})
	})
	orderArchive, err := archiveprovider.Open(ctx, settings, session, archiveprovider.Config{Instance: cfg.Firehose})
	if err != nil {
		return nil, err
	}
	changes, err := changeprovider.Open(ctx, settings, session, changeprovider.Config{Instance: cfg.DynamoDBStreams})
	if err != nil {
		return nil, err
	}
	dynamoOrders, err := table.New[streamOrder](session, table.Config{Name: changes.Table()}, table.Dependencies{})
	if err != nil {
		return nil, err
	}
	delivery, err := openDelivery(settings, session, cfg.EventBridge, cfg.Scheduler, validator)
	if err != nil {
		return nil, err
	}
	queueConfig := queueprovider.DefaultConfig()
	queueConfig.Instance = cfg.InboxQueue
	inbound, err := queueprovider.Open(ctx, settings, session, queueConfig, queue.Dependencies{})
	if err != nil {
		return nil, err
	}
	var openRedis func(context.Context, *config.Snapshot, string) (*redis.Client, error)
	if cfg.RedisIAM {
		openRedis = func(ctx context.Context, snapshot *config.Snapshot, name string) (*redis.Client, error) {
			return cacheprovider.Open(ctx, snapshot, session, cacheprovider.Config{Instance: name})
		}
	}
	roleUpload, err := openRoleUpload(ctx, settings, session)
	if err != nil {
		return nil, err
	}
	var search *opensearch.Client[searchableOrder]
	if cfg.OpenSearch != "" {
		search, err = searchprovider.Open[searchableOrder](ctx, settings, session, searchprovider.Config{Instance: cfg.OpenSearch}, opensearch.Dependencies{})
		if err != nil {
			return nil, err
		}
	}
	access, err := openOrderAccess(ctx, settings, session, cfg.VerifiedPermissions)
	if err != nil {
		return nil, err
	}
	supportVectors, err := openSupportVectorRoutes(ctx, settings, session, session, cfg.SupportVectors, cfg.SupportEmbeddings, validator)
	if err != nil {
		return nil, err
	}
	notify, err := openOrderNotifications(ctx, settings, session, cfg.OrderUpdates)
	if err != nil {
		return nil, err
	}
	destinations := orderDestinations{search: search != nil, realtime: notify != nil}
	transcription, err := openSupportTranscriptionRoutes(ctx, settings, session, cfg.Transcribe)
	if err != nil {
		return nil, err
	}
	placeRoutes, err := openDeliveryPlaceRoutes(ctx, settings, session, cfg.Places, validator)
	if err != nil {
		return nil, err
	}
	deliveryEstimate, err := openDeliveryEstimate(ctx, settings, session, cfg.DeliveryRoutes, validator)
	if err != nil {
		return nil, err
	}
	var workers []func(context.Context) error
	httpApp, err := full.Open(ctx, settings, stack, cfg.Config, full.Dependencies{
		Telemetry: telemetry,
		OpenRedis: openRedis,
		OpenSQL: func(ctx context.Context, snapshot *config.Snapshot, name string) (*atomic.Pool, error) {
			return sqlprovider.Open(ctx, snapshot, sqlprovider.Config{Instance: name})
		},
		Routes: func(ctx context.Context, resources full.Resources) ([]httpapi.Route, error) {
			routes, err := buildRoutes(ctx, resources, validator, destinations, access, quota, func(ctx context.Context, order orderInput) (quote, error) {
				return function.Invoke[orderInput, quote](ctx, pricing, name, order)
			})
			if err != nil {
				return nil, err
			}
			dispatch, err := orderDispatcher(resources.SQL, delivery.events, func(ctx context.Context, record orderSavedEnvelope) error {
				_, err := firehose.PutJSON(ctx, orderArchive, record)
				return err
			}, indexCurrentOrder(resources.SQL.DB(), search), notify)
			if err != nil {
				return nil, err
			}
			projection, err := newStreamProjection(ctx, resources.SQL.DB(), dynamoOrders, changes, validator)
			if err != nil {
				return nil, err
			}
			workers = []func(context.Context) error{policy.Run, stream.run, dispatch, orderConsumer(resources.SQL, inbound, validator, resources.Telemetry.TracerProvider().Tracer("assembled-app/orders")), projection.run}
			routes = append(routes, projection.routes()...)
			routes = append(routes, approvalRoutes(workflow, validator, policy.Current)...)
			routes = append(routes, stream.routes()...)
			notes, err := noteRoutes(ctx, resources.SQL.DB(), noteKey, validator)
			if err != nil {
				return nil, err
			}
			routes = append(routes, notes...)
			routes = append(routes, invoices.route(), images.route(), support, supportSentiment, predictions)
			if search != nil {
				routes = append(routes, orderSearchRoute(search, resources.SQL.DB(), access))
			}
			routes = append(routes, roleUpload...)
			routes = append(routes, supportVectors...)
			routes = append(routes, transcription...)
			routes = append(routes, placeRoutes...)
			routes = append(routes, deliveryEstimate...)
			return append(routes, delivery.routes()...), nil
		},
		OnPanic: func(w http.ResponseWriter, r *http.Request, _ any) {
			slog.ErrorContext(r.Context(), "panic while processing order")
			http.Error(w, "internal server error", http.StatusInternalServerError)
		},
	})
	if err != nil {
		return nil, err
	}
	return &application{http: httpApp, workers: workers, policy: policy, stream: &stream}, nil
}

type applicationSettings struct {
	DeliveryRoutes      string `mapstructure:"delivery_routes"`
	Places              string `mapstructure:"places"`
	Transcribe          string `mapstructure:"transcribe"`
	OrderUpdates        string `mapstructure:"order_updates"`
	SupportVectors      string `mapstructure:"s3vectors"`
	SupportEmbeddings   string `mapstructure:"support_embeddings"`
	VerifiedPermissions string `mapstructure:"verified_permissions"`
	OpenSearch          string `mapstructure:"opensearch"`
	RedisIAM            bool   `mapstructure:"redis_iam"`
	DynamoDBStreams     string `mapstructure:"dynamodbstreams" validate:"required"`
	Firehose            string `mapstructure:"firehose" validate:"required"`
	SageMaker           string `mapstructure:"sagemaker" validate:"required"`
	Comprehend          string `mapstructure:"comprehend" validate:"required"`
	Rekognition         string `mapstructure:"rekognition" validate:"required"`
	Bedrock             string `mapstructure:"bedrock" validate:"required"`
	Textract            string `mapstructure:"textract" validate:"required"`
	KMS                 string `mapstructure:"kms" validate:"required"`
	Kinesis             string `mapstructure:"kinesis" validate:"required"`
	AppConfig           string `mapstructure:"appconfig" validate:"required"`
	SQL                 string `json:"sql" mapstructure:"sql" validate:"required"`
	Redis               string `json:"redis" mapstructure:"redis" validate:"required"`
	Queue               string `json:"queue" mapstructure:"queue" validate:"required"`
	InboxQueue          string `json:"inbox_queue" mapstructure:"inbox_queue" validate:"required,nefield=Queue"`
	Function            string `json:"function" mapstructure:"function" validate:"required"`
	Workflow            string `json:"workflow" mapstructure:"workflow" validate:"required"`
	EventBridge         string `json:"eventbridge" mapstructure:"eventbridge" validate:"required"`
	Scheduler           string `json:"scheduler" mapstructure:"scheduler" validate:"required"`
	Telemetry           string `json:"telemetry" mapstructure:"telemetry" validate:"required"`
}

type appConfig struct {
	DeliveryRoutes      string
	Places              string
	Transcribe          string
	OrderUpdates        string
	SupportVectors      string
	SupportEmbeddings   string
	VerifiedPermissions string
	OpenSearch          string
	RedisIAM            bool
	DynamoDBStreams     string
	Firehose            string
	SageMaker           string
	Comprehend          string
	full.Config
	Function, Workflow, EventBridge, Scheduler             string
	InboxQueue, AppConfig, Kinesis, KMS, Textract, Bedrock string
	Rekognition                                            string
}

var functionName = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func selectedFunction(settings *config.Snapshot) (string, error) {
	var name string
	if err := settings.Decode("lambda.name", &name); err != nil {
		return "", err
	}
	if !functionName.MatchString(name) {
		return "", &config.ConfigError{Field: "lambda.name", Reason: "must contain a Lambda function name"}
	}
	return name, nil
}

func applicationConfig(ctx context.Context, snapshot *config.Snapshot, validator validation.Validator) (appConfig, error) {
	cfg := appConfig{Config: full.DefaultConfig()}
	var selected applicationSettings
	if err := snapshot.Decode("application", &selected); err != nil {
		return cfg, err
	}
	if err := validator.Struct(ctx, selected); err != nil {
		return cfg, err
	}
	cfg.Function, cfg.Workflow = selected.Function, selected.Workflow
	cfg.EventBridge, cfg.Scheduler = selected.EventBridge, selected.Scheduler
	cfg.InboxQueue, cfg.AppConfig, cfg.Kinesis = selected.InboxQueue, selected.AppConfig, selected.Kinesis
	cfg.KMS, cfg.Textract, cfg.Bedrock = selected.KMS, selected.Textract, selected.Bedrock
	cfg.Rekognition, cfg.Comprehend = selected.Rekognition, selected.Comprehend
	cfg.SageMaker, cfg.Firehose = selected.SageMaker, selected.Firehose
	cfg.DynamoDBStreams = selected.DynamoDBStreams
	cfg.RedisIAM = selected.RedisIAM
	cfg.OpenSearch = selected.OpenSearch
	cfg.SupportVectors, cfg.SupportEmbeddings = selected.SupportVectors, selected.SupportEmbeddings
	cfg.Transcribe = selected.Transcribe
	cfg.Places = selected.Places
	cfg.DeliveryRoutes = selected.DeliveryRoutes
	cfg.OrderUpdates = selected.OrderUpdates
	cfg.VerifiedPermissions = selected.VerifiedPermissions
	cfg.SQL, cfg.Redis, cfg.Queue, cfg.Telemetry = selected.SQL, selected.Redis, selected.Queue, selected.Telemetry
	return cfg, nil
}

func decodeHTTP(settings *config.Snapshot, cfg *httpapi.Config) error {
	type hostConfig struct {
		AllowedHosts []string `mapstructure:"allowed_hosts"`
	}
	view := struct {
		Router           hostConfig          `mapstructure:"router"`
		OperationsRouter hostConfig          `mapstructure:"operations_router"`
		Server           router.ServerConfig `mapstructure:"server"`
		OperationsServer router.ServerConfig `mapstructure:"operations_server"`
		EnableOperations bool                `mapstructure:"enable_operations"`
		MaxBodyBytes     int64               `mapstructure:"max_body_bytes"`
	}{Server: cfg.Server, OperationsServer: cfg.OperationsServer, EnableOperations: cfg.EnableOperations, MaxBodyBytes: cfg.MaxBodyBytes}
	if err := settings.Decode("http", &view); err != nil {
		return err
	}
	cfg.Router.AllowedHosts, cfg.OperationsRouter.AllowedHosts = view.Router.AllowedHosts, view.OperationsRouter.AllowedHosts
	cfg.Server, cfg.OperationsServer, cfg.EnableOperations = view.Server, view.OperationsServer, view.EnableOperations
	cfg.MaxBodyBytes = view.MaxBodyBytes
	return nil
}

func buildRoutes(ctx context.Context, resources full.Resources, validator validation.Validator, destinations orderDestinations, access *orderAccess, quota *redislimit.Config, price func(context.Context, orderInput) (quote, error)) ([]httpapi.Route, error) {
	db := resources.SQL.DB()
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS orders (id TEXT PRIMARY KEY, body BLOB NOT NULL);
		CREATE TABLE IF NOT EXISTS order_owners (order_id TEXT PRIMARY KEY, subject TEXT NOT NULL, organization TEXT NOT NULL)`); err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, outboxsqlite.Schema()); err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, inboxsqlite.Schema()+`
		CREATE TABLE IF NOT EXISTS order_projection (
			order_id TEXT PRIMARY KEY, applied INTEGER NOT NULL
		);`); err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, idempotencysqlite.Schema()); err != nil {
		return nil, err
	}
	orders := &handler{
		db: resources.SQL, validate: validator, price: price, destinations: destinations, access: access,
		cache: func(ctx context.Context, id string, body []byte) error {
			return resources.Redis.Native().Set(ctx, "orders:"+id, body, time.Minute).Err()
		},
	}
	var put, get http.Handler = http.HandlerFunc(orders.put), http.HandlerFunc(orders.get)
	if quota != nil {
		limiter, err := redislimit.New(*quota, redislimit.Dependencies{Client: resources.Redis.Native()})
		if err != nil {
			return nil, err
		}
		put, get = limitByTenant(limiter, put), limitByTenant(limiter, get)
	}
	if access != nil {
		put, get = access.authenticate(put), access.authenticate(get)
	}
	return []httpapi.Route{
		{Method: http.MethodPut, Pattern: "/orders/{id}", Handler: put},
		{Method: http.MethodGet, Pattern: "/orders/{id}", Handler: get},
		{Method: http.MethodPost, Pattern: "/orders/quote", Handler: http.HandlerFunc(orders.quote)},
	}, nil
}

type handler struct {
	access       *orderAccess
	destinations orderDestinations
	db           *atomic.Pool
	validate     validation.Validator
	cache        func(context.Context, string, []byte) error
	price        func(context.Context, orderInput) (quote, error)
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()
	user, authenticated := actor(ctx)
	if h.access != nil && !authenticated {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if h.destinations.realtime && !validNotificationID(id) {
		http.Error(w, "invalid order ID for notifications", http.StatusBadRequest)
		return
	}
	key, err := putKey(r.Header)
	if err != nil {
		http.Error(w, "invalid Idempotency-Key", http.StatusBadRequest)
		return
	}
	order, err := decodeOrder(w, r, h.validate)
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	body, err := json.Marshal(order)
	if err != nil {
		http.Error(w, "could not encode order", http.StatusInternalServerError)
		return
	}
	status := http.StatusNoContent
	replayed := false
	err = h.db.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		scope := orderPutScope
		if h.access != nil {
			if err := claimOrder(ctx, tx, id, user); err != nil {
				return err
			}
			scope = protectedOrderScope(user)
		}
		if key == "" {
			return writeOrder(ctx, tx, id, order, body, h.destinations)
		}
		var err error
		status, replayed, err = writeKeyedOrder(ctx, tx, scope, key, id, order, body, h.destinations)
		return err
	})
	switch {
	case errors.Is(err, errOrderAccess):
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	case errors.Is(err, idempotency.ErrConflict):
		http.Error(w, "idempotency key already used for a different request", http.StatusConflict)
		return
	case errors.Is(err, idempotency.ErrInProgress):
		http.Error(w, "idempotency key is in progress", http.StatusConflict)
		return
	case err != nil:
		http.Error(w, "order storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	if !replayed {
		if err := h.cache(ctx, id, body); err != nil {
			slog.WarnContext(ctx, "order cache update failed")
		}
	}
	w.WriteHeader(status)
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), r.PathValue("id")
	var body []byte
	var owner orderIdentity
	err := h.db.DB().QueryRowContext(ctx, `SELECT orders.body, COALESCE(order_owners.subject,''), COALESCE(order_owners.organization,'')
		FROM orders LEFT JOIN order_owners ON order_id=id WHERE id=?`, id).Scan(&body, &owner.subject, &owner.organization)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "order storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	if h.access != nil {
		user, ok := actor(ctx)
		if !ok {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		allowed, err := h.access.canRead(ctx, user, owner, id)
		if err != nil {
			http.Error(w, "order authorization unavailable", http.StatusServiceUnavailable)
			return
		}
		if !allowed {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

type orderInput struct {
	Status   string `json:"status,omitempty" validate:"omitempty,oneof=pending paid cancelled"`
	SKU      string `json:"sku" validate:"required,max=100"`
	Quantity int    `json:"quantity" validate:"gte=1,lte=1000"`
}

type quote struct {
	TotalCents int `json:"total_cents"`
}

func (h *handler) quote(w http.ResponseWriter, r *http.Request) {
	order, err := decodeOrder(w, r, h.validate)
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	result, err := h.price(r.Context(), order)
	if err != nil {
		http.Error(w, "order pricing is unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func decodeOrder(w http.ResponseWriter, r *http.Request, validator validation.Validator) (orderInput, error) {
	var input orderInput
	err := decodeRequest(w, r, validator, &input)
	return input, err
}

func decodeRequest(w http.ResponseWriter, r *http.Request, validator validation.Validator, input any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("expected one JSON document")
	}
	return validator.Struct(r.Context(), input)
}
