// Package transcribe starts and inspects batch Amazon Transcribe jobs.
package transcribe

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/transcribe"
	"github.com/aws/aws-sdk-go-v2/service/transcribe/schemas"
	"github.com/aws/aws-sdk-go-v2/service/transcribe/types"
	"github.com/aws/smithy-go/transport/http/protocol/awsjson"
	"github.com/skolldire/go-engine/aws/core"
)

// Config selects the input and output buckets and spoken language.
type Config struct {
	InputBucket  string `mapstructure:"input_bucket"`
	OutputBucket string `mapstructure:"output_bucket"`
	Language     string `mapstructure:"language"`
}

// ConfigError identifies invalid settings or operation input.
type ConfigError = core.ConfigError

// DefaultConfig selects US English and leaves both buckets for the caller to set.
func DefaultConfig() Config { return Config{Language: "en-US"} }

var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

// Validate checks the names and language. An empty language selects the default.
func (c Config) Validate() error {
	if !bucketName.MatchString(c.InputBucket) || strings.Contains(c.InputBucket, "..") {
		return &ConfigError{Field: "input_bucket", Reason: "must be an S3 bucket name"}
	}
	if !bucketName.MatchString(c.OutputBucket) || strings.Contains(c.OutputBucket, "..") {
		return &ConfigError{Field: "output_bucket", Reason: "must be an S3 bucket name"}
	}
	if c.Language != "" && !slices.Contains(types.LanguageCode("").Values(), types.LanguageCode(c.Language)) {
		return &ConfigError{Field: "language", Reason: "must be a supported Transcribe language code"}
	}
	return nil
}

// Dependencies supplies optional per-operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client manages Transcribe jobs using one pair of S3 buckets.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	deps    Dependencies
}

// New configures a Transcribe client without contacting AWS.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.Language == "" {
		cfg.Language = DefaultConfig().Language
	}
	native := sdk.NewFromConfig(session.Raw(), func(opts *sdk.Options) {
		// AWS Emulator supports Transcribe over AWS JSON 1.1.
		opts.Protocol = awsjson.New11(schemas.Transcribe)
	})
	return &Client{session: session, native: native, cfg: cfg, deps: deps}, nil
}

// Raw exposes the SDK client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// InputBucket is the bucket that holds media for a job.
func (c *Client) InputBucket() string { return c.cfg.InputBucket }

// OutputBucket is the bucket that receives transcripts.
func (c *Client) OutputBucket() string { return c.cfg.OutputBucket }

// JobID is the caller-selected Transcribe job name.
type JobID string

var jobName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,200}$`)

// Validate checks the job name.
func (id JobID) Validate() error {
	if !jobName.MatchString(string(id)) {
		return &ConfigError{Field: "id", Reason: "must be a Transcribe job name of 1 to 200 characters"}
	}
	return nil
}

// MediaFormat identifies a supported input format.
type MediaFormat string

// WAV is Waveform audio. Other supported formats use their Transcribe format name.
const WAV MediaFormat = "wav"

// StartRequest identifies a source object and the new job.
type StartRequest struct {
	ID       JobID
	InputKey string
	Format   MediaFormat
}

// State is the job's current lifecycle status.
type State string

const (
	// Queued indicates a job waiting to start.
	Queued State = "QUEUED"
	// InProgress indicates a running job.
	InProgress State = "IN_PROGRESS"
	// Completed indicates that the transcript is ready.
	Completed State = "COMPLETED"
	// Failed indicates that the job ended with an error.
	Failed State = "FAILED"
)

// Job describes a batch job and its configured S3 output key when completed.
type Job struct {
	ID            JobID  `json:"id"`
	State         State  `json:"state"`
	OutputKey     string `json:"output_key,omitempty"`
	FailureReason string `json:"-"`
}

func outputKey(id JobID) string { return "transcripts/" + string(id) + ".json" }

// Start schedules transcription of an existing object in the input bucket.
func (c *Client) Start(ctx context.Context, req StartRequest) (Job, error) {
	if err := req.ID.Validate(); err != nil {
		return Job{}, err
	}
	if req.InputKey == "" || len(req.InputKey) > 1024 || !utf8.ValidString(req.InputKey) {
		return Job{}, &ConfigError{Field: "input_key", Reason: "must contain 1 to 1024 bytes of valid UTF-8"}
	}
	if !slices.Contains(types.MediaFormat("").Values(), types.MediaFormat(req.Format)) {
		return Job{}, &ConfigError{Field: "format", Reason: "must be a supported media format"}
	}
	location := url.URL{Scheme: "s3", Host: c.cfg.InputBucket, Path: "/" + req.InputKey}
	return core.Call(ctx, c.session, c.deps.Wrap, "start transcription", string(req.ID), func(ctx context.Context) (Job, error) {
		result, err := c.native.StartTranscriptionJob(ctx, &sdk.StartTranscriptionJobInput{
			TranscriptionJobName: aws.String(string(req.ID)), LanguageCode: types.LanguageCode(c.cfg.Language),
			MediaFormat: types.MediaFormat(req.Format), Media: &types.Media{MediaFileUri: aws.String(location.String())},
			OutputBucketName: aws.String(c.cfg.OutputBucket), OutputKey: aws.String(outputKey(req.ID)),
		})
		if err != nil {
			var conflict *types.ConflictException
			if errors.As(err, &conflict) {
				return Job{}, errors.Join(core.ErrAlreadyExists, err)
			}
			return Job{}, err
		}
		return jobResult(req.ID, result.TranscriptionJob)
	})
}

// Status reads the current job state. A completed job returns its configured
// object key, which callers can fetch from OutputBucket with their S3 client.
func (c *Client) Status(ctx context.Context, id JobID) (Job, error) {
	if err := id.Validate(); err != nil {
		return Job{}, err
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "get transcription status", string(id), func(ctx context.Context) (Job, error) {
		result, err := c.native.GetTranscriptionJob(ctx, &sdk.GetTranscriptionJobInput{TranscriptionJobName: aws.String(string(id))})
		if err != nil {
			return Job{}, err
		}
		return jobResult(id, result.TranscriptionJob)
	})
}

func jobResult(id JobID, raw *types.TranscriptionJob) (Job, error) {
	if raw == nil || aws.ToString(raw.TranscriptionJobName) != string(id) {
		return Job{}, errors.New("missing or mismatched Transcribe job ID")
	}
	job := Job{ID: id, State: State(raw.TranscriptionJobStatus)}
	switch job.State {
	case Queued, InProgress:
	case Completed:
		job.OutputKey = outputKey(id)
	case Failed:
		job.FailureReason = aws.ToString(raw.FailureReason)
	default:
		return Job{}, errors.New("unknown Transcribe job state")
	}
	return job, nil
}
