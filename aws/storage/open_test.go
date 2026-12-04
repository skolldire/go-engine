package storage

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
)

func testOpen(t *testing.T, uploader *Client) {
	t.Helper()
	ctx := t.Context()
	const key, payload = "stream", "0123456789abcdef"
	if err := uploader.Put(ctx, key, strings.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := uploader.Delete(ctx, key); err != nil {
			t.Error(err)
		}
	})
	client, err := New(uploader.session, Config{Bucket: uploader.cfg.Bucket, MaxObjectBytes: 4}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	read := func(download *Download, size int64, contentRange, want string) {
		t.Helper()
		got, err := io.ReadAll(download.Body)
		closeErr := download.Body.Close()
		if err != nil || closeErr != nil || string(got) != want || download.Size != size || download.ContentRange != contentRange {
			t.Fatalf("body=%q size=%d range=%q read=%v close=%v", got, download.Size, download.ContentRange, err, closeErr)
		}
	}
	full, err := client.Open(ctx, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	read(full, 16, "", payload)

	partial, err := client.Open(ctx, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	first := make([]byte, 5)
	_, err = io.ReadFull(partial.Body, first)
	if closeErr := partial.Body.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	resumed, err := client.Open(ctx, key, &ByteRange{Start: int64(len(first))})
	if err != nil {
		t.Fatal(err)
	}
	read(resumed, 11, "bytes 5-15/16", payload[len(first):])
	if string(first) != payload[:len(first)] {
		t.Fatalf("first bytes = %q", first)
	}

	end := int64(6)
	bounded, err := client.Open(ctx, key, &ByteRange{Start: 3, End: &end})
	if err != nil {
		t.Fatal(err)
	}
	read(bounded, 4, "bytes 3-6/16", payload[3:7])
	if _, err := client.Open(ctx, key, &ByteRange{Start: 16}); !errors.Is(err, ErrRangeNotSatisfiable) {
		t.Fatalf("range at EOF: %v", err)
	}
}

func TestOpenKeepsStreamAliveAfterMiddlewareReturns(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		select {
		case <-release:
			_, _ = io.WriteString(w, "body")
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Bucket: "objects"}, Dependencies{
		Wrap: func(_ string, call func(context.Context) error) func(context.Context) error {
			return func(ctx context.Context) error {
				ctx, cancel := context.WithCancel(ctx)
				defer cancel()
				return call(ctx)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	download, err := client.Open(ctx, "key", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Body.Close()
	close(release)
	got, err := io.ReadAll(download.Body)
	if err != nil || string(got) != "body" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestOpenWithOptionsPinsConfirmedObject(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("versionId") == "confirmed" {
			_, _ = io.WriteString(w, "original")
			return
		}
		if r.Header.Get("If-Match") != "\"original\"" {
			t.Errorf("missing condition: %v", r.Header.Get("If-Match"))
		}
		w.WriteHeader(http.StatusPreconditionFailed)
	}))
	defer server.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Bucket: "receipts"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.OpenWithOptions(t.Context(), "receipt", OpenOptions{VersionID: "confirmed"})
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(got.Body)
	if closeErr := got.Body.Close(); err != nil || closeErr != nil || string(body) != "original" {
		t.Fatal(string(body), err, closeErr)
	}
	if _, err := client.OpenWithOptions(t.Context(), "receipt", OpenOptions{IfMatch: "\"original\""}); !errors.Is(err, ErrObjectChanged) {
		t.Fatal(err)
	}
}
