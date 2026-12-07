package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/transcribe"
	"github.com/aws/aws-sdk-go-v2/service/transcribe/schemas"
	"github.com/aws/smithy-go/transport/http/protocol/awsjson"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/transcribe"
)

//go:embed testdata/support-voice.wav
var supportVoiceFixture []byte

func checkSupportTranscription(t *testing.T, ctx context.Context, session *core.Session, audio, transcripts *storage.Client, request func(method, path, body string) (int, http.Header, string)) {
	t.Helper()
	const path = "/support/transcriptions"
	if status, _, _ := request(http.MethodPost, path, "plain text"); status != http.StatusUnsupportedMediaType {
		t.Fatalf("invalid WAV: HTTP %d", status)
	}
	status, headers, body := request(http.MethodPost, path, string(supportVoiceFixture))
	var started supportTranscriptionResult
	if err := json.Unmarshal([]byte(body), &started); status != http.StatusAccepted || err != nil || started.Job.ID == "" {
		t.Fatalf("submit WAV: HTTP %d %s (%v)", status, body, err)
	}
	id := started.Job.ID
	service := sdk.NewFromConfig(session.Raw(), func(opts *sdk.Options) {
		opts.Protocol = awsjson.New11(schemas.Transcribe)
	})
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := service.DeleteTranscriptionJob(ctx, &sdk.DeleteTranscriptionJobInput{TranscriptionJobName: aws.String(string(id))})
		return err
	})
	location := path + "/" + string(id)
	if headers.Get("Location") != location {
		t.Fatalf("unexpected job Location %q", headers.Get("Location"))
	}
	uploaded, err := audio.Get(ctx, voiceKey(id))
	if err != nil || !bytes.Equal(uploaded, supportVoiceFixture) {
		t.Fatalf("read input from S3: length %d, %v", len(uploaded), err)
	}
	deadline, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		status, _, body := request(http.MethodGet, location, "")
		var result supportTranscriptionResult
		if err := json.Unmarshal([]byte(body), &result); status != http.StatusOK || err != nil || result.Job.ID != id {
			t.Fatalf("transcription status: HTTP %d %s (%v)", status, body, err)
		}
		switch result.Job.State {
		case transcribe.Completed:
			raw, err := transcripts.Get(ctx, "transcripts/"+string(id)+".json")
			if err != nil {
				t.Fatalf("get generated S3 artifact: %v", err)
			}
			stored, err := transcribe.DecodeTranscript(raw)
			if err != nil || result.Transcript == nil || stored.ID != id || *result.Transcript != stored {
				t.Fatalf("typed transcript mismatch: HTTP %+v, S3 %+v (%v)", result.Transcript, stored, err)
			}
			return
		case transcribe.InProgress, transcribe.Queued:
		default:
			t.Fatalf("unexpected job state %s", result.Job.State)
		}
		select {
		case <-deadline.Done():
			t.Fatal(deadline.Err())
		case <-tick.C:
		}
	}
}
