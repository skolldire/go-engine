// Command quickstart serves health checks and reads a configured S3 bucket.
package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/health"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("quickstart stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	file := viper.DefaultConfig()
	file.Files = []string{"quickstart.yaml"}
	source, err := viper.New(file, viper.Dependencies{FS: os.DirFS(".")})
	if err != nil {
		return err
	}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		return err
	}
	var cfg struct {
		Listen string      `mapstructure:"listen"`
		AWS    core.Config `mapstructure:"aws"`
		Bucket string      `mapstructure:"bucket"`
	}
	if err := snapshot.Decode("", &cfg); err != nil {
		return err
	}
	session, err := core.Load(ctx, cfg.AWS)
	if err != nil {
		return err
	}
	files, err := storage.New(session, storage.Config{Bucket: cfg.Bucket}, storage.Dependencies{})
	if err != nil {
		return err
	}
	checks, err := health.New(health.DefaultConfig())
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if _, err := checks.Ready(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /objects/{key}", func(w http.ResponseWriter, r *http.Request) {
		body, err := files.Get(r.Context(), r.PathValue("key"))
		if err != nil {
			http.Error(w, "object unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, "object", time.Time{}, bytes.NewReader(body))
	})
	slog.Info("serving HTTP", "listen", cfg.Listen)
	server := http.Server{Addr: cfg.Listen, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
