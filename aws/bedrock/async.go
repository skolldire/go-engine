package bedrock

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/skolldire/go-engine/aws/core"
)

var (
	asyncModel = regexp.MustCompile(`^[a-zA-Z_./0-9:-]{1,256}$`)
	asyncToken = regexp.MustCompile(`^[!-~]{1,256}$`)
	asyncARN   = regexp.MustCompile(`^arn:aws(-[^:]+)?:bedrock:[a-z0-9-]{1,20}:[0-9]{12}:async-invoke/[a-z0-9]{12}$`)
	asyncURI   = regexp.MustCompile(`^s3://[a-z0-9][.a-z0-9-]{1,61}[a-z0-9](/.*)?$`)
)

// ErrInvocationFailed indicates a terminal remote failure. Provider failure
// messages can contain sensitive information and are deliberately omitted.
var ErrInvocationFailed = errors.New("aws/bedrock: asynchronous invocation failed")

// AsyncRequest supplies a stable request token and model-specific JSON object.
// Use a new token for every distinct intent.
type AsyncRequest struct {
	Token     string
	Input     map[string]any
	OutputURI string
	KMSKeyID  string
}

// Invocation is a resumable handle with a status snapshot.
type Invocation struct {
	ARN       string
	Status    string
	OutputURI string
}

// StartAsync submits a single native invocation. Persist the returned ARN to
// resume polling. A transport failure does not prove that submission failed.
func (c *Client) StartAsync(ctx context.Context, req AsyncRequest) (string, error) {
	if !asyncModel.MatchString(c.cfg.ModelID) {
		return "", &ConfigError{Field: "model_id", Reason: "invalid asynchronous model identifier"}
	}
	if !asyncToken.MatchString(req.Token) {
		return "", &ConfigError{Field: "token", Reason: "requires 1 to 256 visible ASCII characters"}
	}
	if !validOutput(req.OutputURI) || len(req.KMSKeyID) > 2048 {
		return "", &ConfigError{Field: "output", Reason: "requires an S3 URI and optional KMS key"}
	}
	if len(req.Input) == 0 {
		return "", &ConfigError{Field: "input", Reason: "requires a model input object"}
	}
	output := types.AsyncInvokeS3OutputDataConfig{S3Uri: aws.String(req.OutputURI)}
	if req.KMSKeyID != "" {
		output.KmsKeyId = aws.String(req.KMSKeyID)
	}
	in := &sdk.StartAsyncInvokeInput{ModelId: aws.String(c.cfg.ModelID), ClientRequestToken: aws.String(req.Token), ModelInput: document.NewLazyDocument(req.Input), OutputDataConfig: &types.AsyncInvokeOutputDataConfigMemberS3OutputDataConfig{Value: output}}
	out, err := core.Call(ctx, c.session, nil, "start async invocation", c.cfg.ModelID, func(ctx context.Context) (*sdk.StartAsyncInvokeOutput, error) {
		return c.native.StartAsyncInvoke(ctx, in)
	})
	if err != nil {
		return "", err
	}
	if out == nil || !validARN(aws.ToString(out.InvocationArn)) {
		return "", ErrInvalidResponse
	}
	return *out.InvocationArn, nil
}

func validARN(s string) bool    { return len(s) <= 2048 && asyncARN.MatchString(s) }
func validOutput(s string) bool { return len(s) <= 1024 && asyncURI.MatchString(s) }

// GetAsync reads a single snapshot. Failed is a valid status.
func (c *Client) GetAsync(ctx context.Context, arn string) (Invocation, error) {
	if !validARN(arn) {
		return Invocation{}, &ConfigError{Field: "arn", Reason: "invalid asynchronous invocation ARN"}
	}
	out, err := core.CallRead(ctx, c.session, nil, "get async invocation", "", func(ctx context.Context) (*sdk.GetAsyncInvokeOutput, error) {
		return c.native.GetAsyncInvoke(ctx, &sdk.GetAsyncInvokeInput{InvocationArn: aws.String(arn)})
	})
	if err != nil {
		return Invocation{}, err
	}
	if out == nil || aws.ToString(out.InvocationArn) != arn {
		return Invocation{}, ErrInvalidResponse
	}
	output, ok := out.OutputDataConfig.(*types.AsyncInvokeOutputDataConfigMemberS3OutputDataConfig)
	if !ok || !validOutput(aws.ToString(output.Value.S3Uri)) {
		return Invocation{}, ErrInvalidResponse
	}
	switch out.Status {
	case types.AsyncInvokeStatusInProgress, types.AsyncInvokeStatusCompleted, types.AsyncInvokeStatusFailed:
		return Invocation{arn, string(out.Status), *output.Value.S3Uri}, nil
	default:
		return Invocation{}, ErrInvalidResponse
	}
}

// WaitAsync polls immediately and then at the supplied interval. The context
// must have a deadline. Cancellation stops local waiting only. On error the
// last successfully observed snapshot, if any, is returned.
func (c *Client) WaitAsync(ctx context.Context, arn string, interval time.Duration) (Invocation, error) {
	var last Invocation
	if ctx == nil || interval <= 0 {
		return last, &ConfigError{Field: "wait", Reason: "requires a context and positive polling interval"}
	}
	if _, ok := ctx.Deadline(); !ok {
		return last, &ConfigError{Field: "context", Reason: "requires a deadline"}
	}
	for {
		if err := ctx.Err(); err != nil {
			return last, err
		}
		next, err := c.GetAsync(ctx, arn)
		if err != nil {
			return last, err
		}
		last = next
		switch types.AsyncInvokeStatus(last.Status) {
		case types.AsyncInvokeStatusCompleted:
			return last, nil
		case types.AsyncInvokeStatusFailed:
			return last, ErrInvocationFailed
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return last, ctx.Err()
		case <-timer.C:
		}
	}
}
