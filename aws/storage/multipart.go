package storage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/skolldire/go-engine/aws/core"
)

const (
	minPartSize              = 5 << 20
	maxPartSize              = 5 << 30
	maxParts                 = 10_000
	multipartConfirmationKey = "go-engine-upload"
)

var (
	// ErrMultipartUploadNotFound indicates a missing, completed or aborted upload.
	ErrMultipartUploadNotFound = errors.New("multipart upload not found")
	// ErrMissingUploadParts indicates that some planned parts have not been uploaded at the expected size.
	ErrMissingUploadParts = errors.New("multipart upload has missing or incorrectly sized parts")
)

// MultipartUpload holds the state needed to resume an upload. Store it on the
// server with the application's authorization for the upload.
type MultipartUpload struct {
	Bucket         string `json:"bucket"`
	Key            string `json:"key"`
	ID             string `json:"id"`
	Size           int64  `json:"size"`
	PartSize       int64  `json:"part_size"`
	ConfirmationID string `json:"confirmation_id"`
}

// UploadPart identifies the byte slice to send in one PUT.
type UploadPart struct {
	Number int32 `json:"number"`
	Offset int64 `json:"offset"`
	Size   int64 `json:"size"`
}

// UploadedPart is a receipt for one successful PUT. Save the ETag verbatim
// from the response and the SHA-256 used when signing that part.
type UploadedPart struct {
	Number int32  `json:"number"`
	ETag   string `json:"etag"`
	SHA256 string `json:"sha256"`
}

func (u MultipartUpload) partCount() int64 {
	return 1 + (u.Size-1)/u.PartSize
}

func (u MultipartUpload) part(number int32) UploadPart {
	offset := int64(number-1) * u.PartSize
	return UploadPart{Number: number, Offset: offset, Size: min(u.PartSize, u.Size-offset)}
}

func (u MultipartUpload) validatePlan() error {
	if err := validateKey(u.Key); err != nil {
		return err
	}
	if u.PartSize < minPartSize || u.PartSize > maxPartSize {
		return &ConfigError{Field: "PartSize", Reason: "must be between 5 MiB and 5 GiB"}
	}
	if u.Size <= 0 || u.Size > u.PartSize*maxParts {
		return &ConfigError{Field: "Size", Reason: "must be positive and fit in at most 10000 parts"}
	}
	return nil
}

func (c *Client) validateMultipart(u MultipartUpload) error {
	if u.Bucket != c.cfg.Bucket {
		return &ConfigError{Field: "Bucket", Reason: "must match the client's bucket"}
	}
	if u.ID == "" || u.ConfirmationID == "" {
		return &ConfigError{Field: "ID", Reason: "multipart upload ID and confirmation ID are required"}
	}
	return u.validatePlan()
}

// StartMultipartUpload starts an upload with a known size and fixed part size.
// The final part may be shorter, and MaxObjectBytes does not limit this upload.
func (c *Client) StartMultipartUpload(ctx context.Context, key string, size, partSize int64) (MultipartUpload, error) {
	u := MultipartUpload{Bucket: c.cfg.Bucket, Key: key, Size: size, PartSize: partSize}
	if err := u.validatePlan(); err != nil {
		return MultipartUpload{}, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return MultipartUpload{}, err
	}
	u.ConfirmationID = hex.EncodeToString(nonce[:])
	return core.Call(ctx, c.session, c.deps.Wrap, "start multipart upload", key, func(ctx context.Context) (MultipartUpload, error) {
		out, err := c.native.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
			Bucket: &u.Bucket, Key: &u.Key,
			ChecksumAlgorithm: types.ChecksumAlgorithmSha256, ChecksumType: types.ChecksumTypeComposite,
			Metadata: map[string]string{multipartConfirmationKey: u.ConfirmationID},
		})
		if err != nil {
			return MultipartUpload{}, err
		}
		if aws.ToString(out.UploadId) == "" {
			return MultipartUpload{}, errors.New("S3 response missing multipart upload ID")
		}
		u.ID = *out.UploadId
		return u, nil
	})
}

// PresignPart signs a PUT for the planned part number. Send exactly the part's
// bytes and apply the returned headers. Signing does not contact the S3 bucket.
func (c *Client) PresignPart(ctx context.Context, upload MultipartUpload, number int32, digest string, ttl time.Duration) (PresignedUpload, error) {
	if err := c.validateMultipart(upload); err != nil {
		return PresignedUpload{}, err
	}
	if err := validateSign(upload.Key, ttl); err != nil {
		return PresignedUpload{}, err
	}
	if number < 1 || int64(number) > upload.partCount() {
		return PresignedUpload{}, &ConfigError{Field: "Number", Reason: "must identify a planned upload part"}
	}
	if !validSHA256(digest) {
		return PresignedUpload{}, &ConfigError{Field: "SHA256", Reason: "must be a padded Base64 SHA-256 digest"}
	}
	part := upload.part(number)
	return core.Call(ctx, c.session, c.deps.Wrap, "sign multipart upload part", upload.Key, func(ctx context.Context) (PresignedUpload, error) {
		signed, err := c.presign.PresignUploadPart(ctx, &s3.UploadPartInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
			PartNumber: &part.Number, ContentLength: &part.Size, ChecksumSHA256: &digest,
		}, func(options *s3.PresignOptions) { options.Expires = ttl })
		if err != nil {
			return PresignedUpload{}, err
		}
		headers := signed.SignedHeader.Clone()
		headers.Del("Host")
		headers.Del("Content-Length")
		return PresignedUpload{URL: signed.URL, Headers: headers}, nil
	})
}

// PendingParts returns parts that need a PUT or a new receipt, in part number
// order. Pass nil when no receipts have been saved. Wait for in-flight PUTs first.
func (c *Client) PendingParts(ctx context.Context, upload MultipartUpload, receipts []UploadedPart) ([]UploadPart, error) {
	if err := c.validateMultipart(upload); err != nil {
		return nil, err
	}
	uploaded, err := c.uploadedPartETags(ctx, upload)
	if err != nil {
		return nil, err
	}
	saved := make(map[int32]string, len(receipts))
	for _, receipt := range receipts {
		if validSHA256(receipt.SHA256) {
			saved[receipt.Number] = receipt.ETag
		}
	}
	var pending []UploadPart
	for number := int32(1); int64(number) <= upload.partCount(); number++ {
		if uploaded[number] == "" || uploaded[number] != saved[number] {
			pending = append(pending, upload.part(number))
		}
	}
	return pending, nil
}

func (c *Client) uploadedPartETags(ctx context.Context, upload MultipartUpload) (map[int32]string, error) {
	return core.CallRead(ctx, c.session, c.deps.Wrap, "list multipart upload parts", upload.Key, func(ctx context.Context) (map[int32]string, error) {
		pages := s3.NewListPartsPaginator(c.native, &s3.ListPartsInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
		})
		parts := make(map[int32]string)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				return nil, multipartError(err)
			}
			for _, part := range page.Parts {
				number := aws.ToInt32(part.PartNumber)
				if number >= 1 && int64(number) <= upload.partCount() && aws.ToInt64(part.Size) == upload.part(number).Size {
					parts[number] = aws.ToString(part.ETag)
				}
			}
		}
		return parts, nil
	})
}

// CompleteMultipartUpload assembles the uploaded parts from saved PUT receipts.
// Repeat with the same receipts if the response is lost.
func (c *Client) CompleteMultipartUpload(ctx context.Context, upload MultipartUpload, receipts []UploadedPart) error {
	if err := c.validateMultipart(upload); err != nil {
		return err
	}
	if int64(len(receipts)) != upload.partCount() {
		return fmt.Errorf("%w: expected %d receipts, found %d", ErrMissingUploadParts, upload.partCount(), len(receipts))
	}
	parts := make([]types.CompletedPart, len(receipts))
	for _, part := range receipts {
		if part.Number < 1 || int64(part.Number) > upload.partCount() || part.ETag == "" || !validSHA256(part.SHA256) {
			return &ConfigError{Field: "Receipts", Reason: "each part needs its number, ETag and SHA-256"}
		}
		if parts[part.Number-1].PartNumber != nil {
			return &ConfigError{Field: "Receipts", Reason: "duplicate part number"}
		}
		parts[part.Number-1] = types.CompletedPart{
			PartNumber: aws.Int32(part.Number), ETag: aws.String(part.ETag), ChecksumSHA256: aws.String(part.SHA256),
		}
	}
	_, err := core.Call(ctx, c.session, c.deps.Wrap, "complete multipart upload", upload.Key, func(ctx context.Context) (*s3.CompleteMultipartUploadOutput, error) {
		out, err := c.native.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
			ChecksumType: types.ChecksumTypeComposite, MpuObjectSize: &upload.Size,
			MultipartUpload: &types.CompletedMultipartUpload{Parts: parts},
		})
		return out, multipartError(err)
	})
	if !errors.Is(err, ErrMultipartUploadNotFound) {
		return err
	}
	if confirmErr := c.confirmCompletedMultipart(ctx, upload, parts); confirmErr != nil {
		return errors.Join(err, confirmErr)
	}
	return nil
}

func (c *Client) confirmCompletedMultipart(ctx context.Context, upload MultipartUpload, parts []types.CompletedPart) error {
	got, err := core.CallRead(ctx, c.session, c.deps.Wrap, "confirm upload", upload.Key, func(ctx context.Context) (*s3.HeadObjectOutput, error) {
		return c.native.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: &upload.Bucket, Key: &upload.Key, ChecksumMode: types.ChecksumModeEnabled,
		})
	})
	if err != nil {
		return err
	}
	if got.Metadata[multipartConfirmationKey] != upload.ConfirmationID {
		return errors.New("object belongs to a different upload")
	}
	if aws.ToInt64(got.ContentLength) != upload.Size {
		return ErrUploadSizeMismatch
	}
	hash := sha256.New()
	for _, part := range parts {
		digest, err := base64.StdEncoding.DecodeString(*part.ChecksumSHA256)
		if err != nil {
			return err
		}
		_, _ = hash.Write(digest)
	}
	expected := base64.StdEncoding.EncodeToString(hash.Sum(nil))
	actual := aws.ToString(got.ChecksumSHA256)
	// Some endpoints include the number of parts as a suffix.
	if actual != expected && actual != fmt.Sprintf("%s-%d", expected, len(parts)) {
		return ErrUploadChecksumMismatch
	}
	return nil
}

// AbortMultipartUpload discards an unfinished upload. Stop in-flight PUTs
// first. An upload that no longer exists is treated as already discarded.
func (c *Client) AbortMultipartUpload(ctx context.Context, upload MultipartUpload) error {
	if err := c.validateMultipart(upload); err != nil {
		return err
	}
	_, err := core.Call(ctx, c.session, c.deps.Wrap, "abort multipart upload", upload.Key, func(ctx context.Context) (*s3.AbortMultipartUploadOutput, error) {
		out, err := c.native.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
		})
		if errors.Is(multipartError(err), ErrMultipartUploadNotFound) {
			return out, nil
		}
		return out, err
	})
	return err
}

func multipartError(err error) error {
	var api interface{ ErrorCode() string }
	if errors.As(err, &api) && api.ErrorCode() == "NoSuchUpload" {
		return errors.Join(ErrMultipartUploadNotFound, err)
	}
	return err
}
