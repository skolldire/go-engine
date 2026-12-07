package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/transcribe"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/transcribe"
)

func TestAWSStagingTranscription(t *testing.T) {
	if os.Getenv("GO_ENGINE_TEST_AWS_TRANSCRIBE") != "1" {
		t.Skip("set GO_ENGINE_TEST_AWS_TRANSCRIBE=1 to run against staging AWS")
	}
	region := os.Getenv("GO_ENGINE_TEST_AWS_REGION")
	inputBucket := os.Getenv("GO_ENGINE_TEST_TRANSCRIBE_INPUT_BUCKET")
	outputBucket := os.Getenv("GO_ENGINE_TEST_TRANSCRIBE_OUTPUT_BUCKET")
	if region == "" || inputBucket == "" || outputBucket == "" {
		t.Fatal("set GO_ENGINE_TEST_AWS_REGION, GO_ENGINE_TEST_TRANSCRIBE_INPUT_BUCKET and GO_ENGINE_TEST_TRANSCRIBE_OUTPUT_BUCKET")
	}
	t.Setenv("AWS_IGNORE_CONFIGURED_ENDPOINT_URLS", "true")

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: region})
	if err != nil {
		t.Fatal(err)
	}
	client, err := transcribe.New(session, transcribe.Config{InputBucket: inputBucket, OutputBucket: outputBucket}, transcribe.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	input, err := storage.New(session, storage.Config{Bucket: inputBucket, MaxObjectBytes: maxVoiceBytes}, storage.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	output, err := storage.New(session, storage.Config{Bucket: outputBucket, MaxObjectBytes: transcribe.MaxTranscriptBytes}, storage.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}

	id := transcribe.JobID("go-engine-staging-" + rand.Text())
	key := voiceKey(id)
	outputKey := "transcripts/" + string(id) + ".json"
	deliveryCleanup(t, func(ctx context.Context) error { return input.Delete(ctx, key) })
	if err := input.Put(ctx, key, bytes.NewReader(supportVoiceFixture)); err != nil {
		t.Fatalf("upload WAV: %v", err)
	}
	uploaded, err := input.Get(ctx, key)
	if err != nil || !bytes.Equal(uploaded, supportVoiceFixture) {
		t.Fatalf("verify uploaded WAV: got %d bytes, %v", len(uploaded), err)
	}

	deliveryCleanup(t, func(ctx context.Context) error { return output.Delete(ctx, outputKey) })
	if _, err := client.Start(ctx, transcribe.StartRequest{ID: id, InputKey: key, Format: transcribe.WAV}); err != nil {
		t.Fatalf("start transcription %s: %v", id, err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.Raw().DeleteTranscriptionJob(ctx, &sdk.DeleteTranscriptionJobInput{TranscriptionJobName: aws.String(string(id))})
		return err
	})

	job, err := client.Wait(ctx, id, transcribe.WaitOptions{Interval: 5 * time.Second, Timeout: 9 * time.Minute})
	if err != nil || job.State != transcribe.Completed || job.OutputKey != outputKey {
		t.Fatalf("wait for transcription %s: state %q, output key %q, failure %q, error %v",
			id, job.State, job.OutputKey, job.FailureReason, err)
	}
	result, err := client.Result(ctx, id, output.Get)
	if err != nil {
		t.Fatalf("read transcript %s from S3: %v", id, err)
	}
	if result.ID != id || !strings.Contains(strings.ToLower(result.Text), "order") {
		t.Fatalf("transcript %s has a mismatched job ID or is missing the expected word", id)
	}
}
