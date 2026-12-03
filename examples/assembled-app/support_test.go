package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/skolldire/go-engine/config"
)

func checkSupportClassification(t *testing.T, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/support/classify"
	for _, payload := range []string{`{}`, `{"message":"   "}`, `{"message":"billing","model":"untrusted"}`} {
		if code, _, _ := request(http.MethodPost, path, payload); code != http.StatusBadRequest {
			t.Fatalf("invalid ticket: HTTP %d", code)
		}
	}
	code, _, body := request(http.MethodPost, path, `{"message":"I was charged twice and need a review."}`)
	var result supportClassification
	if err := json.Unmarshal([]byte(body), &result); err != nil || code != http.StatusOK ||
		result != (supportClassification{Category: "billing", Priority: "low"}) {
		t.Fatalf("classification: HTTP %d, body %s, decoding error %v", code, body, err)
	}
}

func TestSelectSupportLLM(t *testing.T) {
	for _, tt := range []struct {
		name     string
		selected supportLLMSelection
		legacy   string
		want     supportLLMSelection
		field    string
	}{
		{name: "bedrock", selected: supportLLMSelection{"bedrock", "aws"}, want: supportLLMSelection{"bedrock", "aws"}},
		{name: "openai", selected: supportLLMSelection{"openai", "local"}, want: supportLLMSelection{"openai", "local"}},
		{name: "legacy", legacy: "support", want: supportLLMSelection{"bedrock", "support"}},
		{name: "unsupported provider", selected: supportLLMSelection{"ollama", "local"}, field: "application.support_llm.provider"},
		{name: "missing instance", selected: supportLLMSelection{Provider: "openai"}, field: "application.support_llm.instance"},
		{name: "ambiguous", selected: supportLLMSelection{"openai", "local"}, legacy: "support", field: "application.support_llm"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectSupportLLM(tt.selected, tt.legacy)
			if tt.field != "" {
				var invalid *config.ConfigError
				if !errors.As(err, &invalid) || invalid.Field != tt.field {
					t.Fatalf("expected configuration field %q, got %v", tt.field, err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("selection = %+v, err = %v", got, err)
			}
		})
	}
}
