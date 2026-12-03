package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/skolldire/go-engine/config"
	redislimit "github.com/skolldire/go-engine/ratelimit/redis"
)

func decodeTenantRateLimit(snapshot *config.Snapshot, authenticated bool) (*redislimit.Config, error) {
	const section = "order_rate_limit"
	if !snapshot.Has(section) {
		return nil, nil
	}
	if !authenticated {
		return nil, &config.ConfigError{Field: section, Reason: "requires application.verified_permissions"}
	}
	var settings struct {
		Namespace string `mapstructure:"namespace"`
		Interval  string `mapstructure:"refill_interval"`
		Burst     int    `mapstructure:"burst"`
	}
	if err := snapshot.Decode(section, &settings); err != nil {
		return nil, err
	}
	interval, err := time.ParseDuration(settings.Interval)
	if err != nil {
		return nil, &config.ConfigError{Field: section + ".refill_interval", Reason: "must be a Go duration"}
	}
	cfg := redislimit.Config{Namespace: settings.Namespace, RefillInterval: interval, Burst: settings.Burst}
	if err := cfg.Validate(); err != nil {
		return nil, &config.ConfigError{Field: section, Reason: err.Error()}
	}
	return &cfg, nil
}

func limitByTenant(limiter *redislimit.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := actor(r.Context())
		if !ok {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		decision, err := limiter.Allow(r.Context(), user.organization, 1)
		if err != nil {
			http.Error(w, "order quota unavailable", http.StatusServiceUnavailable)
			return
		}
		if !decision.Allowed {
			seconds := (decision.RetryAfter-1)/time.Second + 1
			w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
			http.Error(w, "order quota exhausted", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
