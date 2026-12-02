package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/comprehend"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

func sentimentRoute(validator validation.Validator, detect func(context.Context, string) (comprehend.Result, error)) httpapi.Route {
	return httpapi.Route{Method: http.MethodPost, Pattern: "/support/sentiment", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		message, err := supportMessage(w, r, validator)
		if err != nil {
			http.Error(w, "invalid support message", http.StatusBadRequest)
			return
		}
		result, err := detect(r.Context(), message)
		switch {
		case errors.Is(err, core.ErrInvalidInput):
			http.Error(w, "invalid support message", http.StatusBadRequest)
			return
		case err != nil:
			http.Error(w, "support sentiment unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})}
}
