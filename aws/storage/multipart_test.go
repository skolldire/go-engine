package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
)

func testMultipart(t *testing.T, client *Client) {
	t.Helper()
	ctx := t.Context()
	const key = "multipart/resume"
	const partSize = 5 << 20
	payload := bytes.Repeat([]byte("a"), 2*partSize+73)
	copy(payload[partSize:], bytes.Repeat([]byte("b"), partSize))
	copy(payload[2*partSize:], bytes.Repeat([]byte("c"), 73))
	session, err := client.StartMultipartUpload(ctx, key, int64(len(payload)), partSize)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.AbortMultipartUpload(ctx, session); err != nil {
			t.Error(err)
		}
		if err := client.Delete(ctx, key); err != nil {
			t.Error(err)
		}
	})
	pending, err := client.PendingParts(ctx, session, nil)
	if err != nil || len(pending) != 3 {
		t.Fatalf("initial parts = %+v, %v", pending, err)
	}

	var uploaded []int32
	var receipts []UploadedPart
	put := func(client *Client, session MultipartUpload, part UploadPart, corrupt bool) *http.Response {
		t.Helper()
		digest := sha256.Sum256(payload[part.Offset : part.Offset+part.Size])
		signed, err := client.PresignPart(ctx, session, part.Number, base64.StdEncoding.EncodeToString(digest[:]), time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		body := payload[part.Offset : part.Offset+part.Size]
		if corrupt {
			body = bytes.Clone(body)
			body[0] ^= 1
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, signed.URL, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header = signed.Headers.Clone()
		resp, err := client.session.Raw().HTTPClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	send := func(client *Client, session MultipartUpload, part UploadPart) UploadedPart {
		t.Helper()
		resp := put(client, session, part, false)
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
		if err := errors.Join(err, resp.Body.Close()); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("part %d: HTTP %d, %s", part.Number, resp.StatusCode, body)
		}
		uploaded = append(uploaded, part.Number)
		digest := sha256.Sum256(payload[part.Offset : part.Offset+part.Size])
		return UploadedPart{Number: part.Number, ETag: resp.Header.Get("ETag"), SHA256: base64.StdEncoding.EncodeToString(digest[:])}
	}
	bad := put(client, session, pending[0], true)
	if err := bad.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("corrupt PUT returned %d", bad.StatusCode)
	}
	receipts = append(receipts, send(client, session, pending[0]))
	send(client, session, pending[1]) // The PUT succeeded before its receipt was saved.
	if err := client.CompleteMultipartUpload(ctx, session, receipts); !errors.Is(err, ErrMissingUploadParts) {
		t.Fatalf("premature complete: %v", err)
	}

	type checkpoint struct {
		Upload   MultipartUpload
		Receipts []UploadedPart
	}
	state, err := json.Marshal(checkpoint{Upload: session, Receipts: receipts})
	if err != nil {
		t.Fatal(err)
	}
	var restoredState checkpoint
	if err := json.Unmarshal(state, &restoredState); err != nil {
		t.Fatal(err)
	}
	restored, receipts := restoredState.Upload, restoredState.Receipts
	resumed, err := New(client.session, client.cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	pending, err = resumed.PendingParts(ctx, restored, receipts)
	want := []UploadPart{{Number: 2, Offset: partSize, Size: partSize}, {Number: 3, Offset: 2 * partSize, Size: 73}}
	if err != nil || !slices.Equal(pending, want) {
		t.Fatalf("resumed parts = %+v, %v", pending, err)
	}
	for _, part := range pending {
		receipts = append(receipts, send(resumed, restored, part))
	}
	if !slices.Equal(uploaded, []int32{1, 2, 2, 3}) {
		t.Fatalf("uploaded = %v", uploaded)
	}
	badReceipts := slices.Clone(receipts)
	badReceipts[0].ETag = `"invalid-etag"`
	if pending, err := resumed.PendingParts(ctx, restored, badReceipts); err != nil || !slices.Equal(pending, []UploadPart{{Number: 1, Size: partSize}}) {
		t.Fatalf("parts needing a new receipt = %+v, %v", pending, err)
	}
	if pending, err := resumed.PendingParts(ctx, restored, receipts); err != nil || len(pending) != 0 {
		t.Fatalf("parts after restoring receipts = %+v, %v", pending, err)
	}
	if err := resumed.CompleteMultipartUpload(ctx, restored, badReceipts); err == nil {
		t.Fatal("completion accepted an invalid PUT receipt")
	}
	if err := resumed.CompleteMultipartUpload(ctx, restored, receipts); err != nil {
		t.Fatal(err)
	}

	if err := resumed.CompleteMultipartUpload(ctx, restored, receipts); err != nil {
		t.Fatalf("repeated complete: %v", err)
	}
	other := restored
	other.ConfirmationID = "unrelated"
	if err := resumed.CompleteMultipartUpload(ctx, other, receipts); !errors.Is(err, ErrMultipartUploadNotFound) {
		t.Fatalf("accepted unrelated object of same size: %v", err)
	}

	result, err := resumed.Open(ctx, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.New()
	n, err := io.Copy(hash, result.Body)
	if err := errors.Join(err, result.Body.Close()); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	if n != int64(len(payload)) || result.Size != n || !bytes.Equal(hash.Sum(nil), digest[:]) {
		t.Fatalf("downloaded size=%d header=%d hash=%x, want size=%d hash=%x", n, result.Size, hash.Sum(nil), len(payload), digest)
	}

	const canceledKey = "multipart/cancel"
	canceled, err := client.StartMultipartUpload(ctx, canceledKey, int64(len(payload)), partSize)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.AbortMultipartUpload(ctx, canceled); err != nil {
			t.Error(err)
		}
	})
	send(client, canceled, UploadPart{Number: 1, Size: partSize})
	if err := client.AbortMultipartUpload(ctx, canceled); err != nil {
		t.Fatal(err)
	}
	if _, err := client.PendingParts(ctx, canceled, nil); !errors.Is(err, ErrMultipartUploadNotFound) {
		t.Fatalf("canceled session still listable: %v", err)
	}
	if exists, err := client.Exists(ctx, canceledKey); err != nil || exists {
		t.Fatalf("object after abort: exists=%v, err=%v", exists, err)
	}
	resp := put(client, canceled, UploadPart{Number: 2, Offset: partSize, Size: partSize}, false)
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("put after abort returned %d", resp.StatusCode)
	}
}

func TestCompleteMultipartUploadRejectsInvalidReceipts(t *testing.T) {
	// No session or S3 client is installed. Invalid receipts must be
	// rejected before CompleteMultipartUpload attempts an AWS request.
	client := &Client{cfg: Config{Bucket: "objects"}}
	upload := MultipartUpload{
		Bucket: "objects", Key: "multipart/test", ID: "upload-id",
		ConfirmationID: "confirmation-id", PartSize: minPartSize, Size: minPartSize + 1,
	}
	hash := sha256.Sum256([]byte("part"))
	digest := base64.StdEncoding.EncodeToString(hash[:])
	first := UploadedPart{Number: 1, ETag: `"etag-1"`, SHA256: digest}
	second := UploadedPart{Number: 2, ETag: `"etag-2"`, SHA256: digest}
	for _, test := range []struct {
		name     string
		receipts []UploadedPart
		want     error
	}{
		{"missing receipt", []UploadedPart{first}, ErrMissingUploadParts},
		{"zero part number", []UploadedPart{first, {Number: 0, ETag: second.ETag, SHA256: digest}}, core.ErrInvalidInput},
		{"part number above plan", []UploadedPart{first, {Number: 3, ETag: second.ETag, SHA256: digest}}, core.ErrInvalidInput},
		{"duplicate part number", []UploadedPart{first, first}, core.ErrInvalidInput},
		{"missing ETag", []UploadedPart{first, {Number: 2, SHA256: digest}}, core.ErrInvalidInput},
		{"malformed SHA-256", []UploadedPart{first, {Number: 2, ETag: second.ETag, SHA256: "invalid"}}, core.ErrInvalidInput},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := client.CompleteMultipartUpload(t.Context(), upload, test.receipts)
			if !errors.Is(err, test.want) {
				t.Fatalf("CompleteMultipartUpload returned %v, want %v", err, test.want)
			}
		})
	}
}
