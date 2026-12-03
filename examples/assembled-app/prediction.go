package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type predictionInput struct {
	WaitMinutes int `json:"wait_minutes" validate:"gte=0,lte=1440"`
	ReopenCount int `json:"reopen_count" validate:"gte=0,lte=100"`
}

type predictionResult struct {
	Score *float64 `json:"score"`
}

func predictionRoute(validator validation.Validator, predict func(context.Context, predictionInput) (predictionResult, error)) httpapi.Route {
	return httpapi.Route{Method: http.MethodPost, Pattern: "/support/predict", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input predictionInput
		if err := decodeRequest(w, r, validator, &input); err != nil {
			http.Error(w, "invalid prediction input", http.StatusBadRequest)
			return
		}
		result, err := predict(r.Context(), input)
		if err != nil || result.Score == nil {
			http.Error(w, "support prediction unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})}
}
