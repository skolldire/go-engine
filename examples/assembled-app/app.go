// Command assembled-app runs an orders service backed by SQLite, Redis and SQS.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/engine"
	sqlprovider "github.com/skolldire/go-engine/engine/providers/sqlite"
	"github.com/skolldire/go-engine/presets/full"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/router"
)

func open(ctx context.Context, settings *config.Snapshot, stack *engine.Stack) (*httpapi.Application, error) {
	cfg := full.DefaultConfig()
	cfg.SQL, cfg.Redis, cfg.Queue, cfg.Telemetry = "orders", "cache", "orders", "api"
	if err := decodeHTTP(settings, &cfg.HTTP); err != nil {
		return nil, err
	}
	return full.Open(ctx, settings, stack, cfg, full.Dependencies{
		OpenSQL: func(ctx context.Context, snapshot *config.Snapshot, name string) (*atomic.Pool, error) {
			return sqlprovider.Open(ctx, snapshot, sqlprovider.Config{Instance: name})
		},
		Routes: buildRoutes,
		OnPanic: func(w http.ResponseWriter, r *http.Request, _ any) {
			slog.ErrorContext(r.Context(), "panic while processing order")
			http.Error(w, "internal server error", http.StatusInternalServerError)
		},
	})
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

func buildRoutes(ctx context.Context, resources full.Resources) ([]httpapi.Route, error) {
	db := resources.SQL.DB()
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS orders (id TEXT PRIMARY KEY, body BLOB NOT NULL)`); err != nil {
		return nil, err
	}
	orders := &handler{
		db: db,
		publish: func(ctx context.Context, id string) error {
			_, err := queue.SendJSON(ctx, resources.Queue, struct {
				ID string `json:"id"`
			}{id}, nil)
			return err
		},
		cache: func(ctx context.Context, id string, body []byte) error {
			return resources.Redis.Native().Set(ctx, "orders:"+id, body, time.Minute).Err()
		},
	}
	return []httpapi.Route{
		{Method: http.MethodPut, Pattern: "/orders/{id}", Handler: http.HandlerFunc(orders.put)},
		{Method: http.MethodGet, Pattern: "/orders/{id}", Handler: http.HandlerFunc(orders.get)},
	}, nil
}

type handler struct {
	db      *sql.DB
	publish func(context.Context, string) error
	cache   func(context.Context, string, []byte) error
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil || !json.Valid(body) {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	if _, err = h.db.ExecContext(ctx, `INSERT INTO orders (id,body) VALUES (?,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body`, id, body); err != nil {
		http.Error(w, "order storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	if err = h.cache(ctx, id, body); err != nil {
		http.Error(w, "order cache is unavailable", http.StatusServiceUnavailable)
		return
	}
	if err = h.publish(ctx, id); err != nil {
		http.Error(w, "order notifications are unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	var body []byte
	err := h.db.QueryRowContext(r.Context(), `SELECT body FROM orders WHERE id = ?`, r.PathValue("id")).Scan(&body)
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
