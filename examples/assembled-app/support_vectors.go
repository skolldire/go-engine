package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
	vectorsprovider "github.com/skolldire/go-engine/engine/providers/aws/s3vectors"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type supportCaseMetadata struct {
	Category string `json:"category" validate:"required,max=80"`
	Title    string `json:"title" validate:"required,max=200"`
}

type supportVectorInput struct {
	Values   []float32           `json:"values" validate:"required"`
	Metadata supportCaseMetadata `json:"metadata"`
}

type supportVectorQuery struct {
	Values   []float32 `json:"values" validate:"required"`
	Category string    `json:"category" validate:"max=80"`
	TopK     int       `json:"top_k" validate:"gte=0,lte=100"`
}

func openSupportVectorRoutes(ctx context.Context, settings *config.Snapshot, session *core.Session, profile string, validator validation.Validator) ([]httpapi.Route, error) {
	if profile == "" {
		return nil, nil
	}
	client, err := vectorsprovider.Open[supportCaseMetadata](ctx, settings, session, vectorsprovider.Config{Instance: profile}, s3vectors.Dependencies{})
	if err != nil {
		return nil, err
	}
	return []httpapi.Route{
		{Method: http.MethodPut, Pattern: "/support/cases/{id}/vector", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var input supportVectorInput
			if err := decodeRequest(w, r, validator, &input); err != nil {
				http.Error(w, "invalid support vector", http.StatusBadRequest)
				return
			}
			err := client.Put(r.Context(), s3vectors.Vector[supportCaseMetadata]{Key: r.PathValue("id"), Values: input.Values, Metadata: input.Metadata})
			if err != nil {
				writeSupportVectorError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})},
		{Method: http.MethodPost, Pattern: "/support/cases/search", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var input supportVectorQuery
			if err := decodeRequest(w, r, validator, &input); err != nil {
				http.Error(w, "invalid support vector query", http.StatusBadRequest)
				return
			}
			query := s3vectors.Query{Values: input.Values, TopK: input.TopK}
			if input.Category != "" {
				query.Equals = map[string]string{"category": input.Category}
			}
			hits, err := client.Query(r.Context(), query)
			if err != nil {
				writeSupportVectorError(w, err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(hits)
		})},
	}, nil
}

func writeSupportVectorError(w http.ResponseWriter, err error) {
	if errors.Is(err, core.ErrInvalidInput) {
		http.Error(w, "invalid support vector request", http.StatusBadRequest)
		return
	}
	http.Error(w, "support vector index unavailable", http.StatusBadGateway)
}
