package storage_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/storage/storagetest"
)

type verifiedStore interface {
	storage.VerifiedUploader
	OpenWithOptions(context.Context, string, storage.OpenOptions) (*storage.Download, error)
}

type uploadRequest func(context.Context, string, http.Header, io.Reader) error

func uploadContract(t *testing.T, store verifiedStore, upload uploadRequest) {
	t.Helper()
	ctx := t.Context()
	spec := func(body []byte) storage.UploadSpec {
		sum := sha256.Sum256(body)
		return storage.UploadSpec{Size: int64(len(body)), SHA256: base64.StdEncoding.EncodeToString(sum[:])}
	}
	key := "invoice"
	first := []byte("%PDF-1.7")
	const media = "application/pdf"
	put := func(body []byte) {
		t.Helper()
		signed, err := store.PresignUploadWithOptions(ctx, key, spec(body), time.Minute, storage.UploadOptions{ContentType: media})
		if err != nil || signed.Headers.Get("Content-Type") != media {
			t.Fatal(signed, err)
		}
		wrong := signed.Headers.Clone()
		wrong.Set("Content-Type", "image/png")
		if err := upload(ctx, signed.URL, wrong, bytes.NewReader(body)); err == nil {
			t.Fatal("accepted wrong Content-Type")
		}
		if err := upload(ctx, signed.URL, signed.Headers, bytes.NewReader(body)); err != nil {
			t.Fatal(err)
		}
	}
	put(first)
	confirmed, err := store.ConfirmUploadWithMetadata(ctx, key, spec(first))
	if err != nil || confirmed.ContentType != media || confirmed.VersionID == "" {
		t.Fatal(confirmed, err)
	}
	wrong := spec(first)
	wrong.Size++
	if _, err := store.ConfirmUploadWithMetadata(ctx, key, wrong); !errors.Is(err, storage.ErrUploadSizeMismatch) {
		t.Fatal(err)
	}
	wrong = spec([]byte("not-a-pd"))
	if _, err := store.ConfirmUploadWithMetadata(ctx, key, wrong); !errors.Is(err, storage.ErrUploadChecksumMismatch) {
		t.Fatal(err)
	}
	put([]byte("replaced"))
	end := int64(3)
	result, err := store.OpenWithOptions(ctx, key, storage.OpenOptions{VersionID: confirmed.VersionID, Range: &storage.ByteRange{End: &end}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := result.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	body, err := io.ReadAll(result.Body)
	if err != nil || string(body) != "%PDF" || result.ContentRange != "bytes 0-3/8" {
		t.Fatal(string(body), result, err)
	}
}

func versionedDownloadContract(t *testing.T, store storage.VersionedStorage) string {
	t.Helper()
	ctx := t.Context()
	const key = "invoice.xml"
	for _, invalid := range []string{"", "null"} {
		if _, err := store.PresignGetVersionURL(ctx, key, invalid, time.Minute); !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("sign with version %q: %v", invalid, err)
		}
	}
	first, err := store.PutWithVersion(ctx, key, strings.NewReader("<invoice>original</invoice>"))
	if err != nil || first == "" || first == "null" {
		t.Fatalf("write original: version %q, %v", first, err)
	}
	signed, err := store.PresignGetVersionURL(ctx, key, first, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(signed)
	if err != nil || parsed.Query().Get("versionId") != first {
		t.Fatal("download URL did not pin the original version")
	}
	second, err := store.PutWithVersion(ctx, key, strings.NewReader("<invoice>updated</invoice>"))
	if err != nil || second == "" || second == "null" || second == first {
		t.Fatalf("overwrite: version %q, %v", second, err)
	}
	return signed
}

func TestFakeVersionedDownloadContract(t *testing.T) {
	versionedDownloadContract(t, storagetest.New())
}

func recoverXMLContract(t *testing.T, store storage.ConditionalStorage, open func(context.Context, string, storage.OpenOptions) (*storage.Download, error)) {
	t.Helper()
	ctx := t.Context()
	const key, xml = "pending/invoice.xml", "<invoice>signed</invoice>"
	version, err := store.PutIfAbsent(ctx, key, strings.NewReader(xml))
	if err != nil || version == "" || version == "null" {
		t.Fatalf("write XML: version %q, %v", version, err)
	}

	// Simulate a restart with the key and checksum persisted, but no version ID.
	retried, err := store.PutIfAbsent(ctx, key, strings.NewReader("<invoice>replacement</invoice>"))
	if retried != "" || !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("repeat write: version %q, %v", retried, err)
	}
	digest := sha256.Sum256([]byte(xml))
	info, err := store.Head(ctx, key)
	if err != nil || info.VersionID != version || info.Size != int64(len(xml)) ||
		info.SHA256 != base64.StdEncoding.EncodeToString(digest[:]) {
		t.Fatalf("recover metadata: %+v, %v", info, err)
	}
	download, err := open(ctx, key, storage.OpenOptions{VersionID: info.VersionID})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = download.Body.Close() }()
	body, err := io.ReadAll(download.Body)
	if err != nil || string(body) != xml {
		t.Fatalf("recovered XML: %q, %v", body, err)
	}
}

func TestFakeRecoverXMLContract(t *testing.T) {
	store := storagetest.New()
	recoverXMLContract(t, store, store.OpenWithOptions)
}

func TestFakeVerifiedUploadContract(t *testing.T) {
	fake := storagetest.New()
	uploadContract(t, fake, fake.PutPresigned)
}

func TestAWSEmulatorVerifiedUploadContract(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		return
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("verified-contract-%d", time.Now().UnixNano())
	client, err := storage.New(session, storage.Config{Bucket: name}, storage.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Raw().CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &name})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		clean := context.WithoutCancel(ctx)
		versions, err := client.Raw().ListObjectVersions(clean, &s3.ListObjectVersionsInput{Bucket: &name})
		if err != nil {
			t.Error(err)
			return
		}
		for _, version := range versions.Versions {
			if _, err := client.Raw().DeleteObject(clean, &s3.DeleteObjectInput{Bucket: &name, Key: version.Key, VersionId: version.VersionId}); err != nil {
				t.Error(err)
			}
		}
		if _, err := client.Raw().DeleteBucket(clean, &s3.DeleteBucketInput{Bucket: &name}); err != nil {
			t.Error(err)
		}
	})
	_, err = client.Raw().PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{Bucket: &name, VersioningConfiguration: &types.VersioningConfiguration{Status: types.BucketVersioningStatusEnabled}})
	if err != nil {
		t.Fatal(err)
	}
	uploadContract(t, client, func(ctx context.Context, url string, headers http.Header, body io.Reader) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, body)
		if err != nil {
			return err
		}
		req.Header = headers.Clone()
		resp, err := session.Raw().HTTPClient.Do(req)
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			message, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
			return fmt.Errorf("upload HTTP %d: %s", resp.StatusCode, message)
		}
		return nil
	})
	t.Run("versioned download after overwrite", func(t *testing.T) {
		signed := versionedDownloadContract(t, client)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, signed, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := session.Raw().HTTPClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		body, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != http.StatusOK || string(body) != "<invoice>original</invoice>" {
			t.Fatalf("download after overwrite: HTTP %d, %q, %v", resp.StatusCode, body, err)
		}
	})
	t.Run("recover XML after losing the write receipt", func(t *testing.T) {
		recoverXMLContract(t, client, client.OpenWithOptions)
	})
}

func ExampleUploadOptions() {
	fmt.Println(storage.UploadOptions{ContentType: "application/pdf"}.ContentType)
	// Output: application/pdf
}

func ExampleClient_PresignUploadWithOptions() {
	ctx := context.Background()
	var uploader storage.VerifiedUploader = storagetest.New()
	sum := sha256.Sum256([]byte("%PDF"))
	spec := storage.UploadSpec{Size: 4, SHA256: base64.StdEncoding.EncodeToString(sum[:])}
	signed, err := uploader.PresignUploadWithOptions(ctx, "invoice", spec, time.Minute, storage.UploadOptions{ContentType: "application/pdf"})
	fmt.Println(signed.Headers.Get("Content-Type"), err)
	// Output: application/pdf <nil>
}

func ExampleClient_ConfirmUploadWithMetadata() {
	ctx := context.Background()
	store := storagetest.New()
	body := []byte("%PDF")
	sum := sha256.Sum256(body)
	spec := storage.UploadSpec{Size: int64(len(body)), SHA256: base64.StdEncoding.EncodeToString(sum[:])}
	signed, err := store.PresignUploadWithOptions(ctx, "invoice", spec, time.Minute, storage.UploadOptions{ContentType: "application/pdf"})
	if err != nil {
		panic(err)
	}
	if err := store.PutPresigned(ctx, signed.URL, signed.Headers, bytes.NewReader(body)); err != nil {
		panic(err)
	}
	result, err := store.ConfirmUploadWithMetadata(ctx, "invoice", spec)
	fmt.Println(result.ContentType, result.VersionID != "", err)
	// Output: application/pdf true <nil>
}
