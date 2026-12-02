package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/skolldire/go-engine/aws/core"
)

const (
	minPartSize = 5 << 20
	maxPartSize = 5 << 30
	maxParts    = 10_000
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
	Bucket   string `json:"bucket"`
	Key      string `json:"key"`
	ID       string `json:"id"`
	Size     int64  `json:"size"`
	PartSize int64  `json:"part_size"`
}

// UploadPart identifies the byte slice to send in one PUT.
type UploadPart struct {
	Number int32 `json:"number"`
	Offset int64 `json:"offset"`
	Size   int64 `json:"size"`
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
	if u.ID == "" {
		return &ConfigError{Field: "ID", Reason: "multipart upload ID is required"}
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
	return core.Call(ctx, c.session, c.deps.Wrap, "start multipart upload", key, func(ctx context.Context) (MultipartUpload, error) {
		out, err := c.native.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
			Bucket: &u.Bucket, Key: &u.Key,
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
func (c *Client) PresignPart(ctx context.Context, upload MultipartUpload, number int32, ttl time.Duration) (PresignedUpload, error) {
	if err := c.validateMultipart(upload); err != nil {
		return PresignedUpload{}, err
	}
	if err := validateSign(upload.Key, ttl); err != nil {
		return PresignedUpload{}, err
	}
	if number < 1 || int64(number) > upload.partCount() {
		return PresignedUpload{}, &ConfigError{Field: "Number", Reason: "must identify a planned upload part"}
	}
	part := upload.part(number)
	return core.Call(ctx, c.session, c.deps.Wrap, "sign multipart upload part", upload.Key, func(ctx context.Context) (PresignedUpload, error) {
		signed, err := c.presign.PresignUploadPart(ctx, &s3.UploadPartInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
			PartNumber: &part.Number, ContentLength: &part.Size,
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

// PendingParts returns the planned parts missing from S3 or stored with the
// wrong size, in ascending part number order. Wait for in-flight PUTs first.
func (c *Client) PendingParts(ctx context.Context, upload MultipartUpload) ([]UploadPart, error) {
	if err := c.validateMultipart(upload); err != nil {
		return nil, err
	}
	parts, err := c.uploadedParts(ctx, upload)
	if err != nil {
		return nil, err
	}
	var pending []UploadPart
	for number := int32(1); int64(number) <= upload.partCount(); number++ {
		if _, ok := parts[number]; !ok {
			pending = append(pending, upload.part(number))
		}
	}
	return pending, nil
}

func (c *Client) uploadedParts(ctx context.Context, upload MultipartUpload) (map[int32]types.CompletedPart, error) {
	return core.Call(ctx, c.session, c.deps.Wrap, "list multipart upload parts", upload.Key, func(ctx context.Context) (map[int32]types.CompletedPart, error) {
		pages := s3.NewListPartsPaginator(c.native, &s3.ListPartsInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
		})
		parts := make(map[int32]types.CompletedPart)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				return nil, multipartError(err)
			}
			for _, part := range page.Parts {
				number := aws.ToInt32(part.PartNumber)
				if number >= 1 && int64(number) <= upload.partCount() && aws.ToInt64(part.Size) == upload.part(number).Size && aws.ToString(part.ETag) != "" {
					parts[number] = types.CompletedPart{PartNumber: part.PartNumber, ETag: part.ETag}
				}
			}
		}
		return parts, nil
	})
}

// CompleteMultipartUpload assembles all planned parts. Wait for in-flight PUTs
// before completing. The completed object uses the upload's key.
func (c *Client) CompleteMultipartUpload(ctx context.Context, upload MultipartUpload) error {
	if err := c.validateMultipart(upload); err != nil {
		return err
	}
	stored, err := c.uploadedParts(ctx, upload)
	if err != nil {
		return err
	}
	if int64(len(stored)) != upload.partCount() {
		return fmt.Errorf("%w: expected %d parts, found %d", ErrMissingUploadParts, upload.partCount(), len(stored))
	}
	parts := make([]types.CompletedPart, 0, len(stored))
	for number := int32(1); int64(number) <= upload.partCount(); number++ {
		parts = append(parts, stored[number])
	}
	_, err = core.Call(ctx, c.session, c.deps.Wrap, "complete multipart upload", upload.Key, func(ctx context.Context) (*s3.CompleteMultipartUploadOutput, error) {
		out, err := c.native.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
			Bucket: &upload.Bucket, Key: &upload.Key, UploadId: &upload.ID,
			MultipartUpload: &types.CompletedMultipartUpload{Parts: parts},
		})
		return out, multipartError(err)
	})
	return err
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
