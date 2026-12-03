package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine/providers/aws/sts"
	"github.com/skolldire/go-engine/presets/httpapi"
)

const roleUploadMaxBytes = 1 << 20

func openRoleUpload(ctx context.Context, settings *config.Snapshot, source *core.Session) ([]httpapi.Route, error) {
	if !settings.Has("role_upload") {
		return nil, nil
	}
	var cfg struct {
		Profile string `mapstructure:"profile"`
		Bucket  string `mapstructure:"bucket"`
	}
	if err := settings.Decode("role_upload", &cfg); err != nil {
		return nil, err
	}
	storageConfig := storage.Config{Bucket: cfg.Bucket, MaxObjectBytes: roleUploadMaxBytes}
	if err := storageConfig.Validate(); err != nil {
		return nil, err
	}
	assumed, err := sts.Open(ctx, settings, source, sts.Config{Instance: cfg.Profile})
	if err != nil {
		return nil, err
	}
	archive, err := storage.New(assumed, storageConfig, storage.Dependencies{})
	if err != nil {
		return nil, err
	}
	return []httpapi.Route{{Method: http.MethodPut, Pattern: "/uploads", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := http.MaxBytesReader(w, r.Body, roleUploadMaxBytes)
		err := archive.Put(r.Context(), r.URL.Query().Get("key"), body)
		var tooLarge *http.MaxBytesError
		switch {
		case err == nil:
			w.WriteHeader(http.StatusCreated)
		case errors.Is(err, core.ErrAccessDenied):
			http.Error(w, "AccessDenied", http.StatusForbidden)
		case errors.As(err, &tooLarge):
			http.Error(w, "upload exceeds size limit", http.StatusRequestEntityTooLarge)
		case errors.Is(err, core.ErrInvalidInput):
			http.Error(w, "invalid upload", http.StatusBadRequest)
		default:
			http.Error(w, "upload storage unavailable", http.StatusBadGateway)
		}
	})}}, nil
}
