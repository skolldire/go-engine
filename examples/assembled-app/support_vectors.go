package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
	bedrockprovider "github.com/skolldire/go-engine/engine/providers/aws/bedrock"
	vectorsprovider "github.com/skolldire/go-engine/engine/providers/aws/s3vectors"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type supportCaseMetadata struct {
	Category string `json:"category" validate:"required,max=80"`
	GroupID  string `json:"group_id,omitempty"`
	Title    string `json:"title" validate:"required,max=200"`
}

type supportVectorInput struct {
	Text     string              `json:"text"`
	Values   []float32           `json:"values"`
	Metadata supportCaseMetadata `json:"metadata"`
}

type supportVectorQuery struct {
	Text     string    `json:"text"`
	Values   []float32 `json:"values"`
	Category string    `json:"category" validate:"max=80"`
	TopK     int       `json:"top_k" validate:"gte=0,lte=100"`
}

func openSupportVectorRoutes(ctx context.Context, settings *config.Snapshot, session, embeddingSession *core.Session, profile, embeddingProfile string, validator validation.Validator) ([]httpapi.Route, error) {
	maxDistance, err := supportGroupingDistance(settings, profile, embeddingProfile)
	if err != nil {
		return nil, err
	}
	if profile == "" {
		if embeddingProfile != "" {
			return nil, &config.ConfigError{Field: "application.s3vectors", Reason: "is required for support embeddings"}
		}
		return nil, nil
	}
	client, err := vectorsprovider.Open[supportCaseMetadata](ctx, settings, session, vectorsprovider.Config{Instance: profile}, s3vectors.Dependencies{})
	if err != nil {
		return nil, err
	}
	var embed func(context.Context, string) ([]float32, error)
	if embeddingProfile != "" {
		encoder, err := bedrockprovider.Open(ctx, settings, embeddingSession, bedrockprovider.Config{Instance: embeddingProfile})
		if err != nil {
			return nil, err
		}
		if encoder.EmbeddingDimensions() != client.Dimension() {
			return nil, &config.ConfigError{Field: "application.support_embeddings", Reason: "embedding and index dimensions must match"}
		}
		embed = encoder.Embed
	}
	return supportVectorRoutes(client, embed, validator, maxDistance), nil
}

func supportVectorRoutes(client *s3vectors.Client[supportCaseMetadata], embed func(context.Context, string) ([]float32, error), validator validation.Validator, maxDistance *float64) []httpapi.Route {
	routes := []httpapi.Route{
		{Method: http.MethodPut, Pattern: "/support/cases/{id}/vector", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var input supportVectorInput
			if err := decodeRequest(w, r, validator, &input); err != nil || input.Metadata.GroupID != "" {
				http.Error(w, "invalid support vector", http.StatusBadRequest)
				return
			}
			values, err := supportVectorValues(r.Context(), input.Values, input.Text, embed)
			if err != nil {
				writeSupportVectorError(w, err)
				return
			}
			vector := s3vectors.Vector[supportCaseMetadata]{Key: r.PathValue("id"), Values: values, Metadata: input.Metadata}
			if maxDistance != nil {
				groupID, err := supportCaseGroupID(r.Context(), client, vector, *maxDistance)
				if err != nil {
					writeSupportVectorError(w, err)
					return
				}
				vector.Metadata.GroupID = groupID
			}
			if err := client.Put(r.Context(), vector); err != nil {
				writeSupportVectorError(w, err)
				return
			}
			if vector.Metadata.GroupID != "" {
				w.Header().Set("X-Support-Group-ID", vector.Metadata.GroupID)
			}
			w.WriteHeader(http.StatusNoContent)
		})},
	}
	search := func(maxDistance *float64) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var input supportVectorQuery
			if err := decodeRequest(w, r, validator, &input); err != nil {
				http.Error(w, "invalid support vector query", http.StatusBadRequest)
				return
			}
			values, err := supportVectorValues(r.Context(), input.Values, input.Text, embed)
			if err != nil {
				writeSupportVectorError(w, err)
				return
			}
			query := s3vectors.Query{Values: values, TopK: input.TopK}
			if input.Category != "" {
				query.Equals = map[string]string{"category": input.Category}
			}
			hits, err := client.Query(r.Context(), query)
			if err != nil {
				writeSupportVectorError(w, err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if maxDistance != nil {
				_ = json.NewEncoder(w).Encode(groupSupportCases(hits, *maxDistance))
				return
			}
			_ = json.NewEncoder(w).Encode(hits)
		}
	}
	routes = append(routes, httpapi.Route{Method: http.MethodPost, Pattern: "/support/cases/search", Handler: search(nil)})
	if maxDistance != nil {
		routes = append(routes, httpapi.Route{Method: http.MethodPost, Pattern: "/support/cases/group", Handler: search(maxDistance)})
	}
	return routes
}

func supportVectorValues(ctx context.Context, values []float32, text string, embed func(context.Context, string) ([]float32, error)) ([]float32, error) {
	switch {
	case text != "" && len(values) == 0 && embed != nil:
		return embed(ctx, text)
	case text == "" && len(values) != 0:
		return values, nil
	default:
		return nil, core.ErrInvalidInput
	}
}

func writeSupportVectorError(w http.ResponseWriter, err error) {
	if errors.Is(err, core.ErrInvalidInput) {
		http.Error(w, "invalid support vector request", http.StatusBadRequest)
		return
	}
	http.Error(w, "support vector service unavailable", http.StatusBadGateway)
}
