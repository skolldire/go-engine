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
	"github.com/skolldire/go-engine/aws/function"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/secretsmanager"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/engine"
	policyprovider "github.com/skolldire/go-engine/engine/providers/aws/appconfig"
	functionprovider "github.com/skolldire/go-engine/engine/providers/aws/function"
	queueprovider "github.com/skolldire/go-engine/engine/providers/aws/queue"
	sqlprovider "github.com/skolldire/go-engine/engine/providers/sqlite"
	"github.com/skolldire/go-engine/idempotency"
	idempotencysqlite "github.com/skolldire/go-engine/idempotency/sqlite"
	inboxsqlite "github.com/skolldire/go-engine/inbox/sqlite"
	outboxsqlite "github.com/skolldire/go-engine/outbox/sqlite"
	awspreset "github.com/skolldire/go-engine/presets/aws"
	"github.com/skolldire/go-engine/presets/full"
	"github.com/skolldire/go-engine/presets/httpapi"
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
	var workers []func(context.Context) error
	httpApp, err := full.Open(ctx, settings, stack, cfg.Config, full.Dependencies{
		Telemetry: telemetry,
		OpenSQL: func(ctx context.Context, snapshot *config.Snapshot, name string) (*atomic.Pool, error) {
			return sqlprovider.Open(ctx, snapshot, sqlprovider.Config{Instance: name})
		},
		Routes: func(ctx context.Context, resources full.Resources) ([]httpapi.Route, error) {
			routes, err := buildRoutes(ctx, resources, validator, func(ctx context.Context, order orderInput) (quote, error) {
				return function.Invoke[orderInput, quote](ctx, pricing, name, order)
			})
			if err != nil {
				return nil, err
			}
			dispatch, err := orderDispatcher(resources.SQL, delivery.events)
			if err != nil {
				return nil, err
			}
			workers = []func(context.Context) error{policy.Run, dispatch, orderConsumer(resources.SQL, inbound, validator)}
			routes = append(routes, approvalRoutes(workflow, validator, policy.Current)...)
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
	return &application{http: httpApp, workers: workers, policy: policy}, nil
}

type applicationSettings struct {
	AppConfig   string `mapstructure:"appconfig" validate:"required"`
	SQL         string `json:"sql" mapstructure:"sql" validate:"required"`
	Redis       string `json:"redis" mapstructure:"redis" validate:"required"`
	Queue       string `json:"queue" mapstructure:"queue" validate:"required"`
	InboxQueue  string `json:"inbox_queue" mapstructure:"inbox_queue" validate:"required,nefield=Queue"`
	Function    string `json:"function" mapstructure:"function" validate:"required"`
	Workflow    string `json:"workflow" mapstructure:"workflow" validate:"required"`
	EventBridge string `json:"eventbridge" mapstructure:"eventbridge" validate:"required"`
	Scheduler   string `json:"scheduler" mapstructure:"scheduler" validate:"required"`
	Telemetry   string `json:"telemetry" mapstructure:"telemetry" validate:"required"`
}

type appConfig struct {
	full.Config
	Function, Workflow, EventBridge, Scheduler string
	InboxQueue, AppConfig                      string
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
	cfg.InboxQueue, cfg.AppConfig = selected.InboxQueue, selected.AppConfig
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
	}{Server: cfg.Server, OperationsServer: cfg.OperationsServer, EnableOperations: cfg.EnableOperations}
	if err := settings.Decode("http", &view); err != nil {
		return err
	}
	cfg.Router.AllowedHosts, cfg.OperationsRouter.AllowedHosts = view.Router.AllowedHosts, view.OperationsRouter.AllowedHosts
	cfg.Server, cfg.OperationsServer, cfg.EnableOperations = view.Server, view.OperationsServer, view.EnableOperations
	return nil
}

func buildRoutes(ctx context.Context, resources full.Resources, validator validation.Validator, price func(context.Context, orderInput) (quote, error)) ([]httpapi.Route, error) {
	db := resources.SQL.DB()
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS orders (id TEXT PRIMARY KEY, body BLOB NOT NULL)`); err != nil {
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
		db: resources.SQL, validate: validator, price: price,
		cache: func(ctx context.Context, id string, body []byte) error {
			return resources.Redis.Native().Set(ctx, "orders:"+id, body, time.Minute).Err()
		},
	}
	return []httpapi.Route{
		{Method: http.MethodPut, Pattern: "/orders/{id}", Handler: http.HandlerFunc(orders.put)},
		{Method: http.MethodGet, Pattern: "/orders/{id}", Handler: http.HandlerFunc(orders.get)},
		{Method: http.MethodPost, Pattern: "/orders/quote", Handler: http.HandlerFunc(orders.quote)},
	}, nil
}

type handler struct {
	db       *atomic.Pool
	validate validation.Validator
	cache    func(context.Context, string, []byte) error
	price    func(context.Context, orderInput) (quote, error)
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()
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
		if key == "" {
			return writeOrder(ctx, tx, id, order, body)
		}
		var err error
		status, replayed, err = writeKeyedOrder(ctx, tx, key, id, order, body)
		return err
	})
	switch {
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
	var body []byte
	err := h.db.DB().QueryRowContext(r.Context(), `SELECT body FROM orders WHERE id = ?`, r.PathValue("id")).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "order storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

type orderInput struct {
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
