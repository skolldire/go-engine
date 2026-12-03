// Package stepfunctions starts and inspects AWS Step Functions Standard workflows.
package stepfunctions

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/aws/smithy-go"
	"github.com/skolldire/go-engine/aws/core"
)

const maxJSONBytes = 256 << 10

// Config binds the client to a provisioned Standard state machine.
type Config struct {
	StateMachineARN string `json:"state_machine_arn" mapstructure:"state_machine_arn"`
}

// ConfigError reports invalid settings or input.
type ConfigError = core.ConfigError

// DefaultConfig leaves the state machine for deployment configuration.
func DefaultConfig() Config { return Config{} }

var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

// Validate checks that the configured ARN identifies a named state machine.
func (c Config) Validate() error {
	_, err := stateMachine(c.StateMachineARN)
	return err
}

func stateMachine(value string) (arn.ARN, error) {
	resource, err := arn.Parse(value)
	if err != nil || resource.Service != "states" || resource.Region == "" || resource.AccountID == "" || len(value) > 256 {
		return arn.ARN{}, &ConfigError{Field: "StateMachineARN", Reason: "requires a Step Functions state machine ARN"}
	}
	name, ok := strings.CutPrefix(resource.Resource, "stateMachine:")
	parts := strings.Split(name, ":")
	if !ok || len(parts) > 2 || !namePattern.MatchString(parts[0]) || len(parts) == 2 && !namePattern.MatchString(parts[1]) {
		return arn.ARN{}, &ConfigError{Field: "StateMachineARN", Reason: "requires a state machine name with an optional version or alias"}
	}
	return resource, nil
}

// ExecutionID is an opaque execution identifier returned by Start.
type ExecutionID string

// Status is the lifecycle state of a Standard execution.
type Status string

// Lifecycle states returned by Describe.
const (
	Running        Status = "RUNNING"
	Succeeded      Status = "SUCCEEDED"
	Failed         Status = "FAILED"
	TimedOut       Status = "TIMED_OUT"
	Aborted        Status = "ABORTED"
	PendingRedrive Status = "PENDING_REDRIVE"
)

var (
	// ErrPending indicates that an execution has no terminal result yet.
	ErrPending = errors.New("workflow result is pending")
	// ErrExecutionFailed indicates an unsuccessful terminal execution.
	ErrExecutionFailed = errors.New("workflow execution did not succeed")
	// ErrInvalidResult indicates an unexpected state or output that cannot be decoded.
	ErrInvalidResult = errors.New("invalid workflow result")
)

// Execution is a snapshot of an execution. Output is populated on success.
type Execution struct {
	Status      Status
	Output      json.RawMessage
	FailureCode string
}

// ExecutionError reports the terminal status and the workflow's failure code.
type ExecutionError struct {
	Status Status
	Code   string
}

func (e *ExecutionError) Error() string {
	return "workflow execution ended with status " + string(e.Status)
}
func (e *ExecutionError) Unwrap() error { return ErrExecutionFailed }

// Workflow is the application port for starting and inspecting executions.
type Workflow interface {
	Start(ctx context.Context, name string, input any) (ExecutionID, error)
	Describe(ctx context.Context, id ExecutionID) (Execution, error)
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client starts and describes executions of the configured workflow.
type Client struct {
	session *core.Session
	native  *sfn.Client
	machine arn.ARN
	wrap    core.Middleware
}

// New binds the client to a state machine without making a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	machine, err := stateMachine(cfg.StateMachineARN)
	if err != nil {
		return nil, err
	}
	return &Client{session: session, native: sfn.NewFromConfig(session.Raw()), machine: machine, wrap: deps.Wrap}, nil
}

// Raw returns the native client for provisioning and advanced operations.
func (c *Client) Raw() *sfn.Client { return c.native }

// Start marshals input as JSON and starts the workflow. An empty name lets AWS
// assign a name. Choose a stable name when the caller needs safe retries.
func (c *Client) Start(ctx context.Context, name string, input any) (ExecutionID, error) {
	if name != "" && !namePattern.MatchString(name) {
		return "", &ConfigError{Field: "Name", Reason: "requires an execution name of at most 80 letters, digits, dashes or underscores"}
	}
	body, err := json.Marshal(input)
	if err != nil {
		return "", errors.Join(core.ErrInvalidInput, err)
	}
	if len(body) > maxJSONBytes {
		return "", &ConfigError{Field: "Input", Reason: "exceeds the workflow JSON size limit"}
	}
	request := &sfn.StartExecutionInput{StateMachineArn: aws.String(c.machine.String()), Input: aws.String(string(body))}
	if name != "" {
		request.Name = aws.String(name)
	}
	return core.Call(ctx, c.session, c.wrap, "start workflow", "", func(ctx context.Context) (ExecutionID, error) {
		out, err := c.native.StartExecution(ctx, request)
		if err != nil {
			return "", classify(err)
		}
		id := ExecutionID(aws.ToString(out.ExecutionArn))
		if !c.owns(id) {
			return "", ErrInvalidResult
		}
		return id, nil
	})
}

// Describe returns current status and, for a successful execution, its JSON output.
func (c *Client) Describe(ctx context.Context, id ExecutionID) (Execution, error) {
	if !c.owns(id) {
		return Execution{}, &ConfigError{Field: "ExecutionID", Reason: "requires an execution ID for the configured workflow"}
	}
	return core.CallRead(ctx, c.session, c.wrap, "describe workflow execution", "", func(ctx context.Context) (Execution, error) {
		out, err := c.native.DescribeExecution(ctx, &sfn.DescribeExecutionInput{ExecutionArn: aws.String(string(id))})
		if err != nil {
			return Execution{}, classify(err)
		}
		status := Status(out.Status)
		switch status {
		case Succeeded:
			raw := aws.ToString(out.Output)
			if len(raw) > maxJSONBytes || !json.Valid([]byte(raw)) {
				return Execution{}, ErrInvalidResult
			}
			return Execution{Status: status, Output: json.RawMessage(raw)}, nil
		case Running, PendingRedrive:
			return Execution{Status: status}, nil
		case Failed, TimedOut, Aborted:
			return Execution{Status: status, FailureCode: aws.ToString(out.Error)}, nil
		default:
			return Execution{}, ErrInvalidResult
		}
	})
}

func (c *Client) owns(id ExecutionID) bool {
	execution, err := arn.Parse(string(id))
	if err != nil || len(id) > 256 || execution.Partition != c.machine.Partition || execution.Service != c.machine.Service ||
		execution.Region != c.machine.Region || execution.AccountID != c.machine.AccountID {
		return false
	}
	machine, _, _ := strings.Cut(strings.TrimPrefix(c.machine.Resource, "stateMachine:"), ":")
	executionName, ok := strings.CutPrefix(execution.Resource, "execution:"+machine+":")
	return ok && namePattern.MatchString(executionName)
}

// Result decodes a successful execution snapshot without making a request.
func Result[T any](execution Execution) (T, error) {
	var value T
	switch execution.Status {
	case Running, PendingRedrive:
		return value, ErrPending
	case Failed, TimedOut, Aborted:
		return value, &ExecutionError{Status: execution.Status, Code: execution.FailureCode}
	case Succeeded:
		if err := json.Unmarshal(execution.Output, &value); err != nil {
			var zero T
			return zero, errors.Join(ErrInvalidResult, err)
		}
		return value, nil
	default:
		return value, ErrInvalidResult
	}
}

func classify(err error) error {
	var api smithy.APIError
	if !errors.As(err, &api) {
		return err
	}
	switch api.ErrorCode() {
	case "ExecutionDoesNotExist", "StateMachineDoesNotExist":
		return errors.Join(core.ErrNotFound, err)
	case "ExecutionAlreadyExists":
		return errors.Join(core.ErrAlreadyExists, err)
	case "InvalidArn", "InvalidName", "InvalidExecutionInput":
		return errors.Join(core.ErrInvalidInput, err)
	case "KmsAccessDeniedException":
		return errors.Join(core.ErrAccessDenied, err)
	case "ExecutionLimitExceeded", "KmsThrottlingException":
		return errors.Join(core.ErrThrottled, err)
	default:
		return err
	}
}
