package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
)

func testDirectUpload(t *testing.T, c *Client) {
	t.Helper()
	ctx := t.Context()
	const key = "direct/attachment.txt"
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := c.Delete(cleanup, key); err != nil {
			t.Error(err)
		}
	})
	data := []byte("direct attachment")
	digest := sha256.Sum256(data)
	spec := UploadSpec{Size: int64(len(data)), SHA256: base64.StdEncoding.EncodeToString(digest[:])}
	signed, err := c.PresignUpload(ctx, key, spec, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	transport := c.session.Raw().HTTPClient
	if transport == nil {
		t.Fatal("AWS Emulator requires a trusted HTTP client")
	}
	put := func(body []byte) (int, string) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, signed.URL, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header = signed.Headers.Clone()
		resp, err := transport.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response, readErr := io.ReadAll(io.LimitReader(resp.Body, 8192))
		if err := errors.Join(readErr, resp.Body.Close()); err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(response)
	}
	if status, response := put(data); status != http.StatusOK {
		t.Fatalf("direct upload: HTTP %d, %s", status, response)
	}
	got, err := c.ConfirmUpload(ctx, key, spec)
	if err != nil || got.Key != key || got.Size != spec.Size || got.SHA256 != spec.SHA256 {
		t.Fatalf("confirm upload: %+v, %v", got, err)
	}
	wrongSize := spec
	wrongSize.Size++
	if _, err := c.ConfirmUpload(ctx, key, wrongSize); !errors.Is(err, ErrUploadSizeMismatch) {
		t.Fatalf("wrong size: %v", err)
	}
	wrongSum := spec
	other := sha256.Sum256([]byte("different bytes"))
	wrongSum.SHA256 = base64.StdEncoding.EncodeToString(other[:])
	if _, err := c.ConfirmUpload(ctx, key, wrongSum); !errors.Is(err, ErrUploadChecksumMismatch) {
		t.Fatalf("wrong checksum: %v", err)
	}
	corrupt := bytes.Clone(data)
	corrupt[0] ^= 1
	if status, response := put(corrupt); status < 400 || status >= 500 {
		t.Fatalf("corrupt upload: expected 4xx, got HTTP %d, %s", status, response)
	}
	download, err := c.PresignGetURL(ctx, key, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, download, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	downloaded, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(len(data))+1))
	if err := errors.Join(readErr, resp.Body.Close()); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !bytes.Equal(downloaded, data) {
		t.Fatalf("direct download: HTTP %d, %q", resp.StatusCode, downloaded)
	}
	if err := c.Put(ctx, key, strings.NewReader("replacement")); err != nil {
		t.Fatal(err)
	}
	changed, err := c.OpenWithOptions(ctx, key, OpenOptions{IfMatch: got.ETag})
	if changed != nil {
		_ = changed.Body.Close()
	}
	if !errors.Is(err, ErrObjectChanged) {
		t.Fatal(err)
	}

}

func TestPresignVerifiedUpload(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: "https://127.0.0.1:9297"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Bucket: "uploads", MaxObjectBytes: 8}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("file"))
	spec := UploadSpec{Size: 4, SHA256: base64.StdEncoding.EncodeToString(digest[:])}
	signed, err := client.PresignUpload(ctx, "folder/file", spec, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(signed.URL)
	if err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	headers := strings.Split(query.Get("X-Amz-SignedHeaders"), ";")
	if !slices.Contains(headers, "content-length") {
		t.Fatalf("size was not signed: %v", headers)
	}
	checksumSigned := slices.Contains(headers, "x-amz-checksum-sha256") && signed.Headers.Get("X-Amz-Checksum-Sha256") == spec.SHA256
	if !checksumSigned && query.Get("X-Amz-Checksum-Sha256") != spec.SHA256 && query.Get("x-amz-checksum-sha256") != spec.SHA256 {
		t.Fatal("checksum was not signed")
	}
	if signed.Headers.Get("Host") != "" || signed.Headers.Get("Content-Length") != "" {
		t.Fatal("transport-managed headers should be omitted")
	}
	for _, invalid := range []UploadSpec{{Size: 9, SHA256: spec.SHA256}, {Size: -1, SHA256: spec.SHA256}, {Size: 4, SHA256: "not a digest"}} {
		if _, err := client.PresignUpload(ctx, "folder/file", invalid, time.Minute); !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("invalid upload spec: %v", err)
		}
	}
}

func TestConfirmUploadRejectsUnverifiableChecksum(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	digest := sha256.Sum256([]byte("file"))
	spec := UploadSpec{Size: 4, SHA256: base64.StdEncoding.EncodeToString(digest[:])}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead || r.Header.Get("X-Amz-Checksum-Mode") != "ENABLED" {
			t.Errorf("expected HEAD with checksum mode enabled, got %s", r.Method)
		}
		w.Header().Set("Content-Length", "4")
		if strings.HasSuffix(r.URL.Path, "/composite") {
			w.Header().Set("X-Amz-Checksum-Sha256", spec.SHA256)
			w.Header().Set("X-Amz-Checksum-Type", "COMPOSITE")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Bucket: "uploads"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"missing-checksum", "composite"} {
		if _, err := client.ConfirmUpload(t.Context(), key, spec); !errors.Is(err, ErrUploadChecksumUnavailable) {
			t.Fatalf("%s: expected unavailable checksum, got %v", key, err)
		}
	}
}
