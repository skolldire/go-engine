package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

func TestTenantRateLimitConfig(t *testing.T) {
	for _, test := range []struct {
		name          string
		section       map[string]any
		authenticated bool
		invalid       bool
	}{
		{name: "disabled"},
		{name: "valid", section: map[string]any{"namespace": "orders", "refill_interval": "5s", "burst": 2}, authenticated: true},
		{name: "authentication required", section: map[string]any{"namespace": "orders", "refill_interval": "5s", "burst": 2}, invalid: true},
		{name: "invalid interval", section: map[string]any{"namespace": "orders", "refill_interval": "bad", "burst": 2}, authenticated: true, invalid: true},
		{name: "invalid burst", section: map[string]any{"namespace": "orders", "refill_interval": "5s", "burst": 0}, authenticated: true, invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := map[string]any{}
			if test.section != nil {
				values["order_rate_limit"] = test.section
			}
			snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{quotaTestSource(values)}})
			if err != nil {
				t.Fatal(err)
			}
			quota, err := decodeTenantRateLimit(snapshot, test.authenticated)
			if test.invalid {
				if !errors.Is(err, config.ErrInvalidConfig) {
					t.Fatalf("expected invalid configuration, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if test.section == nil && quota != nil {
				t.Fatal("expected rate limiting disabled")
			}
			if test.section != nil && (quota == nil || quota.RefillInterval != 5*time.Second || quota.Burst != 2 || quota.Namespace != "orders") {
				t.Fatalf("unexpected quota: %+v", quota)
			}
		})
	}
}

type quotaTestSource config.Document

func (s quotaTestSource) Load(context.Context) (config.Document, error) {
	return config.Document(s), nil
}
