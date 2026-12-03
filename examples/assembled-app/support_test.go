package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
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

func supportTestYAML(t *testing.T, ctx context.Context, session *core.Session, name, text string) string {
	t.Helper()
	azure := os.Getenv("GO_ENGINE_TEST_AZURE_OPENAI_ENDPOINT")
	ollama := os.Getenv("GO_ENGINE_TEST_OLLAMA_ENDPOINT")
	if azure != "" && ollama != "" {
		t.Fatal("select one support provider per integration run")
	}
	switch {
	case azure != "":
		t.Log("using the Azure OpenAI endpoint for support classification")
		deployment := os.Getenv("GO_ENGINE_TEST_AZURE_OPENAI_DEPLOYMENT")
		key := os.Getenv("GO_ENGINE_TEST_AZURE_OPENAI_API_KEY")
		if deployment == "" || key == "" {
			t.Fatal("set GO_ENGINE_TEST_AZURE_OPENAI_DEPLOYMENT and GO_ENGINE_TEST_AZURE_OPENAI_API_KEY")
		}
		secret := name + "/azure-openai-key"
		service := secretsmanager.NewFromConfig(session.Raw())
		if _, err := service.CreateSecret(ctx, &secretsmanager.CreateSecretInput{
			Name: aws.String(secret), SecretString: aws.String(key),
		}); err != nil {
			t.Fatal(err)
		}
		deliveryCleanup(t, func(ctx context.Context) error {
			_, err := service.DeleteSecret(ctx, &secretsmanager.DeleteSecretInput{
				SecretId: aws.String(secret), ForceDeleteWithoutRecovery: aws.Bool(true),
			})
			return err
		})
		return useOpenAITestInstance(text, azure, deployment) +
			fmt.Sprintf("        api_key_header: true\n        token: %q\n", "${secret:"+secret+"}")
	case ollama != "":
		t.Log("using Ollama for support classification")
		model := os.Getenv("GO_ENGINE_TEST_OLLAMA_MODEL")
		if model == "" {
			t.Fatal("set GO_ENGINE_TEST_OLLAMA_MODEL to the installed model")
		}
		return useOpenAITestInstance(text, ollama, model)
	default:
		return text
	}
}

func useOpenAITestInstance(text, endpoint, model string) string {
	text = strings.Replace(text, "    provider: bedrock", "    provider: openai", 1)
	return text + fmt.Sprintf("\nllm:\n  openai:\n    instances:\n      support:\n        endpoint: %q\n        model: %q\n", endpoint, model)
}

func TestSupportLLMEntraProfile(t *testing.T) {
	for _, tc := range []struct {
		name, fields, invalidField string
		missing                    bool
	}{
		{"managed identity", "        identity: production\n", "", false},
		{"unknown profile", "        identity: missing\n", "", true},
		{"conflicting API key", "        identity: production\n        api_key_header: true\n", "llm.openai.identity", false},
		{"conflicting token", "        identity: production\n        token: fixture-only\n", "llm.openai.identity", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			yaml := `azure:
  identity:
    instances:
      production:
        mode: managed_identity
        client_id: 00000000-0000-0000-0000-000000000001
llm:
  openai:
    instances:
      support:
        endpoint: https://fixture.invalid/openai/v1/chat/completions
        model: support-deployment
` + tc.fields
			file := viper.DefaultConfig()
			file.Files = []string{"azure.yaml"}
			source, err := viper.New(file, viper.Dependencies{FS: fstest.MapFS{"azure.yaml": {Data: []byte(yaml)}}})
			if err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			settings, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
			if err != nil {
				t.Fatal(err)
			}
			provider, err := openSupportLLM(ctx, settings, nil, supportLLMSelection{Provider: "openai", Instance: "support"})
			if tc.missing {
				if !errors.Is(err, config.ErrSectionMissing) {
					t.Fatalf("expected missing identity profile, got %v", err)
				}
				return
			}
			if tc.invalidField == "" {
				if err != nil || provider == nil {
					t.Fatalf("opening profile: %v", err)
				}
				return
			}
			var invalid *config.ConfigError
			if !errors.As(err, &invalid) || invalid.Field != tc.invalidField {
				t.Fatalf("expected field %q, got %v", tc.invalidField, err)
			}
		})
	}
}
