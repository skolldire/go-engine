package storagetest

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
)

type directUpload struct {
	key         string
	spec        storage.UploadSpec
	contentType string
	until       time.Time
}

func (s *Store) save(key string, body []byte, contentType string, storeChecksum bool) string {
	s.sequence++
	sum := sha256.Sum256(body)
	item := object{body: body, created: time.Now(), version: strconv.FormatUint(s.sequence, 10), etag: "\"" + hex.EncodeToString(sum[:]) + "\"", contentType: contentType}
	if storeChecksum {
		item.sha256 = base64.StdEncoding.EncodeToString(sum[:])
	}
	if s.versions[key] == nil {
		s.versions[key] = make(map[string]object)
	}
	s.versions[key][item.version] = item
	s.objects[key] = item
	return item.version
}

func (s *Store) find(ctx context.Context, key, version string) (object, error) {
	if ctx == nil || key == "" {
		return object{}, core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return object{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.objects[key]
	if version != "" {
		item, ok = s.versions[key][version]
	}
	if !ok {
		return object{}, core.ErrNotFound
	}
	return item, nil
}

func validUpload(spec storage.UploadSpec) bool {
	result, err := base64.StdEncoding.Strict().DecodeString(spec.SHA256)
	return spec.Size >= 0 && spec.Size <= storage.DefaultConfig().MaxObjectBytes && err == nil && len(result) == sha256.Size && base64.StdEncoding.EncodeToString(result) == spec.SHA256
}

// PresignUpload authorizes a simulated direct upload.
func (s *Store) PresignUpload(ctx context.Context, key string, spec storage.UploadSpec, ttl time.Duration) (storage.PresignedUpload, error) {
	return s.PresignUploadWithOptions(ctx, key, spec, ttl, storage.UploadOptions{})
}

// PresignUploadWithOptions authorizes a simulated upload with an optional type.
func (s *Store) PresignUploadWithOptions(ctx context.Context, key string, spec storage.UploadSpec, ttl time.Duration, opts storage.UploadOptions) (storage.PresignedUpload, error) {
	base, err := fakeURL(ctx, "verified-put", key, ttl)
	if err != nil {
		return storage.PresignedUpload{}, err
	}
	if !validUpload(spec) || ttl > 7*24*time.Hour {
		return storage.PresignedUpload{}, core.ErrInvalidInput
	}
	headers := make(http.Header)
	headers.Set("X-Amz-Checksum-Sha256", spec.SHA256)
	if opts.ContentType != "" {
		if _, _, err := mime.ParseMediaType(opts.ContentType); err != nil || strings.ContainsAny(opts.ContentType, "\r\n") || strings.TrimSpace(opts.ContentType) != opts.ContentType {
			return storage.PresignedUpload{}, core.ErrInvalidInput
		}
		headers.Set("Content-Type", opts.ContentType)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequence++
	url := base + "?id=" + strconv.FormatUint(s.sequence, 10)
	s.uploads[url] = directUpload{key, spec, opts.ContentType, time.Now().Add(ttl)}
	return storage.PresignedUpload{URL: url, Headers: headers}, nil
}

// PutPresigned simulates the HTTP PUT to a URL issued by this store.
func (s *Store) PutPresigned(ctx context.Context, url string, headers http.Header, reader io.Reader) error {
	if ctx == nil || reader == nil {
		return core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.RLock()
	upload, ok := s.uploads[url]
	s.mu.RUnlock()
	if !ok || time.Now().After(upload.until) || (upload.contentType != "" && upload.contentType != headers.Get("Content-Type")) || headers.Get("X-Amz-Checksum-Sha256") != upload.spec.SHA256 {
		return core.ErrAccessDenied
	}
	body, err := io.ReadAll(io.LimitReader(reader, upload.spec.Size+1))
	if err != nil {
		return err
	}
	if err := verify(body, upload.spec); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.save(upload.key, body, headers.Get("Content-Type"), true)
	return nil
}

// ConfirmUpload confirms the simulated object's stored bytes.
func (s *Store) ConfirmUpload(ctx context.Context, key string, spec storage.UploadSpec) (storage.ConfirmedUpload, error) {
	result, err := s.ConfirmUploadWithMetadata(ctx, key, spec)
	return result.ConfirmedUpload, err
}

// ConfirmUploadWithMetadata returns the simulated object version and media type.
func (s *Store) ConfirmUploadWithMetadata(ctx context.Context, key string, spec storage.UploadSpec) (storage.ConfirmedUploadMetadata, error) {
	if !validUpload(spec) {
		return storage.ConfirmedUploadMetadata{}, core.ErrInvalidInput
	}
	item, err := s.find(ctx, key, "")
	if err != nil {
		return storage.ConfirmedUploadMetadata{}, err
	}
	if err := verify(item.body, spec); err != nil {
		return storage.ConfirmedUploadMetadata{}, err
	}
	return storage.ConfirmedUploadMetadata{ConfirmedUpload: storage.ConfirmedUpload{Key: key, UploadSpec: spec, ETag: item.etag, VersionID: item.version}, ContentType: item.contentType}, nil
}

func verify(body []byte, spec storage.UploadSpec) error {
	if int64(len(body)) != spec.Size {
		return storage.ErrUploadSizeMismatch
	}
	sum := sha256.Sum256(body)
	if base64.StdEncoding.EncodeToString(sum[:]) != spec.SHA256 {
		return storage.ErrUploadChecksumMismatch
	}
	return nil
}

var _ storage.VerifiedUploader = (*Store)(nil)
