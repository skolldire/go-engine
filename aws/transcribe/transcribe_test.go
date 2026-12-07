package transcribe

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"

	"github.com/aws/smithy-go/encoding/cbor"
	"github.com/skolldire/go-engine/aws/core"
)

func TestStartAndStatus(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/cbor")
		w.Header().Set("Smithy-Protocol", "rpc-v2-cbor")
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		value, err := cbor.Decode(data)
		req, ok := value.(cbor.Map)
		if err != nil || !ok {
			t.Errorf("invalid CBOR request: %v", err)
			w.WriteHeader(400)
			return
		}
		if req["TranscriptionJobName"] != cbor.String("voice-1") {
			t.Errorf("wrong job %+v", req)
		}
		job := cbor.Map{"TranscriptionJobName": cbor.String("voice-1"), "LanguageCode": cbor.String("en-US")}
		switch path.Base(r.URL.Path) {
		case "StartTranscriptionJob":
			media, _ := req["Media"].(cbor.Map)
			if media["MediaFileUri"] != cbor.String("s3://recordings/voice%20note.wav") ||
				req["OutputBucketName"] != cbor.String("transcripts") || req["OutputKey"] != cbor.String("transcripts/voice-1.json") ||
				req["LanguageCode"] != cbor.String("en-US") || req["MediaFormat"] != cbor.String("wav") {
				t.Errorf("unexpected request %+v", req)
			}
			job["TranscriptionJobStatus"] = cbor.String("IN_PROGRESS")
		case "GetTranscriptionJob":
			job["TranscriptionJobStatus"] = cbor.String("COMPLETED")
			job["Transcript"] = cbor.Map{"TranscriptFileUri": cbor.String("https://example.com/untrusted.json")}
		default:
			t.Error("unexpected operation")
			w.WriteHeader(400)
			return
		}
		_, _ = w.Write(cbor.Encode(cbor.Map{"TranscriptionJob": job}))
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{InputBucket: "recordings", OutputBucket: "transcripts", Language: "en-US"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	job, err := client.Start(ctx, StartRequest{ID: "voice-1", InputKey: "voice note.wav", Format: WAV})
	if err != nil || job.State != InProgress {
		t.Fatalf("start %+v %v", job, err)
	}
	job, err = client.Status(ctx, job.ID)
	if err != nil || job.State != Completed || job.OutputKey != "transcripts/voice-1.json" {
		t.Fatalf("status %+v %v", job, err)
	}
	job, err = client.Wait(ctx, "voice-1", DefaultWaitOptions())
	if err != nil || job.State != Completed {
		t.Fatal(job, err)
	}
	transcript, err := client.Result(ctx, "voice-1", func(_ context.Context, key string) ([]byte, error) {
		if key != "transcripts/voice-1.json" {
			t.Error(key)
		}
		return []byte(`{"jobName":"voice-1","status":"COMPLETED","results":{"transcripts":[{"transcript":"verified object"}]}}`), nil
	})
	if err != nil || transcript.Text != "verified object" {
		t.Fatal(transcript, err)
	}

}
func TestDecodeTranscript(t *testing.T) {
	got, err := DecodeTranscript([]byte(`{"jobName":"voice-1","status":"COMPLETED","results":{"transcripts":[{"transcript":"Check my order."}]}}`))
	if err != nil || got.ID != "voice-1" || got.Text != "Check my order." {
		t.Fatalf("got %+v %v", got, err)
	}
	if _, err := DecodeTranscript([]byte(`{"jobName":"voice-1","status":"COMPLETED","results":{"transcripts":[{}]}}`)); err == nil {
		t.Fatal("missing transcript field accepted")
	}
	empty, err := DecodeTranscript([]byte(`{"jobName":"voice-1","status":"COMPLETED","results":{"transcripts":[{"transcript":""}]}}`))
	if err != nil || empty.ID != "voice-1" || empty.Text != "" {
		t.Fatalf("empty transcript %+v %v", empty, err)
	}
}
func FuzzDecodeTranscript(f *testing.F) {
	f.Add([]byte(`{"jobName":"voice-1","status":"COMPLETED","results":{"transcripts":[{"transcript":"hello"}]}}`))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = DecodeTranscript(data) })
}
