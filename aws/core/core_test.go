package core

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/smithy-go"
)

func TestLoad(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Region = "us-east-1"
	cfg.Endpoint = "https://127.0.0.1:9297"
	session, err := Load(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if session.Region() != cfg.Region || session.Endpoint() != cfg.Endpoint || session.Timeout() <= 0 {
		t.Fatal("shared configuration was not preserved")
	}
	cfg.Endpoint = "https://test:secret@localhost"
	_, err = Load(t.Context(), cfg)
	var field *ConfigError
	if !errors.Is(err, ErrInvalidInput) || !errors.As(err, &field) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestErrorMapping(t *testing.T) {
	tests := map[string]error{
		"NotFoundException":              ErrNotFound,
		"QueueDoesNotExist":              ErrNotFound,
		"ResourceAlreadyExistsException": ErrAlreadyExists,
		"AccessDeniedException":          ErrAccessDenied,
		"RequestThrottled":               ErrThrottled,
		"InvalidParameterValue":          ErrInvalidInput,
		"RequestTimeout":                 ErrTimeout,
	}
	for code, want := range tests {
		cause := &smithy.GenericAPIError{Code: code, Message: "private info"}
		err := OperationError("send", "pedidos", "us-east-1", cause)
		var original *smithy.GenericAPIError
		if !errors.Is(err, want) || !errors.As(err, &original) || original != cause ||
			strings.Contains(err.Error(), "private info") || !strings.Contains(err.Error(), "pedidos") {
			t.Errorf("%s mapped to %v", code, err)
		}
	}
	if err := OperationError("send", "pedidos", "", context.Canceled); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("https://127.0.0.1:9297")
	f.Add("https://foo:bar@example.com")
	f.Fuzz(func(t *testing.T, endpoint string) {
		cfg := DefaultConfig()
		cfg.Endpoint = endpoint
		if err := cfg.Validate(); err != nil && !errors.Is(err, ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
