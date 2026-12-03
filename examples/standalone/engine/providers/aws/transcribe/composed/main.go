package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/transcribe"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/transcribe"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func main() {
	id := adapter.JobID(os.Getenv("TRANSCRIBE_JOB_ID"))
	if id == "" {
		return
	}
	if err := run(context.Background(), id); err != nil {
		slog.Error("Read transcription status", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, id adapter.JobID) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	doc := source{"aws": map[string]any{"transcribe": map[string]any{"instances": map[string]any{
		"support-voice": map[string]any{"input_bucket": os.Getenv("TRANSCRIBE_INPUT_BUCKET"), "output_bucket": os.Getenv("TRANSCRIBE_OUTPUT_BUCKET")},
	}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		return err
	}
	client, err := transcribe.Open(ctx, snapshot, session, transcribe.Config{Instance: "support-voice"}, adapter.Dependencies{})
	if err != nil {
		return err
	}
	job, err := client.Status(ctx, id)
	if err != nil {
		return err
	}
	slog.Info("Transcription status", "id", job.ID, "state", job.State)
	return nil
}
