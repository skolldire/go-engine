package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/transcribe"
)

func main() {
	id := transcribe.JobID(os.Getenv("TRANSCRIBE_JOB_ID"))
	if id == "" {
		return
	}
	if err := run(context.Background(), id); err != nil {
		slog.Error("Start transcription", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, id transcribe.JobID) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	cfg := transcribe.Config{InputBucket: os.Getenv("TRANSCRIBE_INPUT_BUCKET"), OutputBucket: os.Getenv("TRANSCRIBE_OUTPUT_BUCKET")}
	client, err := transcribe.New(session, cfg, transcribe.Dependencies{})
	if err != nil {
		return err
	}
	job, err := client.Start(ctx, transcribe.StartRequest{ID: id, InputKey: os.Getenv("TRANSCRIBE_INPUT_KEY"), Format: transcribe.WAV})
	if err != nil {
		return err
	}
	slog.Info("Transcription accepted", "id", job.ID, "state", job.State)
	return nil
}
