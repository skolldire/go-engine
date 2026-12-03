// Package full composes a named SQL pool, Redis client, queue and instrumented HTTP application.
package full

import (
	"context"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/atomic"
	redis "github.com/skolldire/go-engine/database/redis/native"
	"github.com/skolldire/go-engine/engine"
	queueprovider "github.com/skolldire/go-engine/engine/providers/aws/queue"
	redisprovider "github.com/skolldire/go-engine/engine/providers/redis"
	telemetryprovider "github.com/skolldire/go-engine/engine/providers/telemetry"
	"github.com/skolldire/go-engine/health"
	awspreset "github.com/skolldire/go-engine/presets/aws"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/router"
	routerotel "github.com/skolldire/go-engine/router/otel"
	"github.com/skolldire/go-engine/telemetry/otel"
	"go.opentelemetry.io/otel/propagation"
)

// Config selects named provider instances and the HTTP application settings.
type Config struct {
	SQL, Redis, Queue, Telemetry string
	HTTP                         httpapi.Config
}

// ConfigError reports invalid construction inputs.
type ConfigError = config.ConfigError

// DefaultConfig selects default instances. The application supplies HTTP hosts and listeners.
func DefaultConfig() Config {
	return Config{SQL: "default", Redis: "default", Queue: "default", Telemetry: "default", HTTP: httpapi.DefaultConfig()}
}

// Validate checks the explicit instance names and server configuration.
func (c Config) Validate() error {
	if c.SQL == "" || c.Redis == "" || c.Queue == "" || c.Telemetry == "" {
		return &ConfigError{Field: "Instances", Reason: "SQL, Redis, queue and telemetry aliases are required"}
	}
	return c.HTTP.Validate()
}

// Resources contains the typed resources passed to the application's route factory.
type Resources struct {
	SQL       *atomic.Pool
	Redis     *redis.Client
	Queue     queue.Queue
	Telemetry *otel.Provider
}

// Dependencies supplies the application SQL provider, route factory and optional telemetry settings.
type Dependencies struct {
	// OpenRedis optionally supplies the selected Redis client. The stack owns it.
	OpenRedis func(context.Context, *config.Snapshot, string) (*redis.Client, error)
	OpenSQL   func(context.Context, *config.Snapshot, string) (*atomic.Pool, error)
	Routes    func(context.Context, Resources) ([]httpapi.Route, error)
	OnPanic   func(http.ResponseWriter, *http.Request, any)
	Telemetry otel.Dependencies
	Queue     queue.Dependencies
}

// Open builds an HTTP app and transfers closers into the caller's stack.
// Close the stack after service shutdown or a startup error.
func Open(ctx context.Context, snapshot *config.Snapshot, stack *engine.Stack, cfg Config, deps Dependencies) (*httpapi.Application, error) {
	if ctx == nil || snapshot == nil || stack == nil || deps.OpenSQL == nil || deps.Routes == nil {
		return nil, &ConfigError{Field: "Input", Reason: "context, snapshot, stack, SQL provider and routes are required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	db, err := deps.OpenSQL(ctx, snapshot, cfg.SQL)
	if err != nil {
		return nil, err
	}
	if err = stack.Defer("sql", func(context.Context) error { return db.Close() }); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if deps.OpenRedis == nil {
		deps.OpenRedis = func(ctx context.Context, snapshot *config.Snapshot, instance string) (*redis.Client, error) {
			return redisprovider.Open(ctx, snapshot, redisprovider.Config{Instance: instance}, redis.Dependencies{})
		}
	}
	cache, err := deps.OpenRedis(ctx, snapshot, cfg.Redis)
	if err != nil {
		return nil, err
	}
	if err = stack.Defer("redis", func(context.Context) error { return cache.Close() }); err != nil {
		return nil, errors.Join(err, cache.Close())
	}
	session, err := awspreset.Load(ctx, snapshot, awspreset.DefaultConfig())
	if err != nil {
		return nil, err
	}
	qcfg := queueprovider.DefaultConfig()
	qcfg.Instance = cfg.Queue
	if deps.Queue.Wrap == nil {
		deps.Queue.Wrap, err = awspreset.RetryReads(awspreset.DefaultRetryConfig())
		if err != nil {
			return nil, err
		}
	}
	events, err := queueprovider.Open(ctx, snapshot, session, qcfg, deps.Queue)
	if err != nil {
		return nil, err
	}
	signals, err := telemetryprovider.Open(ctx, snapshot, telemetryprovider.Config{Instance: cfg.Telemetry}, deps.Telemetry)
	if err != nil {
		return nil, err
	}
	if err = stack.Defer("telemetry", signals.Shutdown); err != nil {
		return nil, errors.Join(err, signals.Shutdown(ctx))
	}
	mw, err := routerotel.New(routerotel.DefaultConfig(), routerotel.Dependencies{
		TracerProvider: signals.TracerProvider(), MeterProvider: signals.MeterProvider(), Propagator: propagation.TraceContext{},
	})
	if err != nil {
		return nil, err
	}
	registry, err := health.New(health.DefaultConfig())
	if err != nil {
		return nil, err
	}
	if err = registry.Register("sql", health.CheckerFunc(db.Check)); err != nil {
		return nil, err
	}
	if err = registry.Register("redis", health.CheckerFunc(cache.Ping)); err != nil {
		return nil, err
	}
	routes, err := deps.Routes(ctx, Resources{SQL: db, Redis: cache, Queue: events, Telemetry: signals})
	if err != nil {
		return nil, err
	}
	return httpapi.New(cfg.HTTP, httpapi.Dependencies{
		Routes: routes, Health: registry, Middleware: []router.Middleware{mw}, OnPanic: deps.OnPanic,
	})
}
