package main

import (
	"context"
	"strings"

	"github.com/skolldire/go-engine/aws/core"
	azure "github.com/skolldire/go-engine/azure/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	bedrockprovider "github.com/skolldire/go-engine/engine/providers/aws/bedrock"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
	"github.com/skolldire/go-engine/llm/openai"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type supportLLMSelection struct {
	Provider string `mapstructure:"provider"`
	Instance string `mapstructure:"instance"`
}

func selectSupportLLM(selected supportLLMSelection, legacy string) (supportLLMSelection, error) {
	if legacy != "" {
		if selected != (supportLLMSelection{}) {
			return selected, &config.ConfigError{Field: "application.support_llm", Reason: "cannot be combined with application.bedrock"}
		}
		selected = supportLLMSelection{Provider: "bedrock", Instance: legacy}
	}
	if selected.Provider != "bedrock" && selected.Provider != "openai" {
		return selected, &config.ConfigError{Field: "application.support_llm.provider", Reason: "must be bedrock or openai"}
	}
	if strings.TrimSpace(selected.Instance) == "" {
		return selected, &config.ConfigError{Field: "application.support_llm.instance", Reason: "requires a named instance"}
	}
	return selected, nil
}

func openSupportRoute(ctx context.Context, settings *config.Snapshot, session *core.Session, selected supportLLMSelection, validator validation.Validator) (httpapi.Route, error) {
	provider, err := openSupportLLM(ctx, settings, session, selected)
	if err != nil {
		return httpapi.Route{}, err
	}
	return supportRoute(validator, func(ctx context.Context, message string) (supportClassification, error) {
		return llm.ConverseJSON(ctx, provider, llm.Request[supportClassification]{
			Input:    llm.Input{System: supportInstructions, Prompt: message, Schema: []byte(supportSchema)},
			Validate: validateSupportClassification,
		})
	}), nil
}

func openSupportLLM(ctx context.Context, settings *config.Snapshot, session *core.Session, selected supportLLMSelection) (llm.Provider, error) {
	switch selected.Provider {
	case "bedrock":
		client, err := bedrockprovider.Open(ctx, settings, session, bedrockprovider.Config{Instance: selected.Instance})
		if err != nil {
			return nil, err
		}
		return bedrock.New(client)
	case "openai":
		instance := struct {
			openai.Config `mapstructure:",squash"`
			Token         string `mapstructure:"token"`
			Identity      string `mapstructure:"identity"`
		}{Config: openai.DefaultConfig()}
		if err := engine.DecodeInstance(settings, "llm.openai", selected.Instance, &instance); err != nil {
			return nil, err
		}
		var deps openai.Dependencies
		if instance.Identity != "" {
			if instance.Token != "" || instance.APIKeyHeader {
				return nil, &config.ConfigError{Field: "llm.openai.identity", Reason: "cannot be combined with token or api_key_header"}
			}
			tokens, err := openEntraTokens(settings, instance.Identity)
			if err != nil {
				return nil, err
			}
			deps.Credentials = tokens
		} else if token := instance.Token; token != "" {
			deps.Credentials = func(context.Context) (string, error) { return token, nil }
		}
		return openai.New(instance.Config, deps)
	default:
		return nil, &config.ConfigError{Field: "application.support_llm.provider", Reason: "must be bedrock or openai"}
	}
}

func openEntraTokens(settings *config.Snapshot, instance string) (func(context.Context) (string, error), error) {
	cfg := azure.DefaultConfig()
	if err := engine.DecodeInstance(settings, "azure.identity", instance, &cfg); err != nil {
		return nil, err
	}
	session, err := azure.New(cfg, azure.Dependencies{})
	if err != nil {
		return nil, err
	}
	return session.TokenSource(azure.CognitiveServicesScope)
}
