// Package scheduler schedules one-time JSON deliveries to SQS.
package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	sdk "github.com/aws/aws-sdk-go-v2/service/scheduler"
	"github.com/aws/aws-sdk-go-v2/service/scheduler/types"
	"github.com/skolldire/go-engine/aws/core"
)

const maxPayloadBytes = 256 << 10

// Config binds the scheduler to a provisioned standard SQS queue and execution role.
type Config struct {
	QueueARN string `json:"queue_arn" mapstructure:"queue_arn"`
	RoleARN  string `json:"role_arn" mapstructure:"role_arn"`
	Group    string `json:"group" mapstructure:"group"`
}

// ConfigError describes invalid settings or input.
type ConfigError = core.ConfigError

// DefaultConfig selects the default schedule group.
func DefaultConfig() Config { return Config{Group: "default"} }

var (
	scheduleName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	queueName    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
)

// Validate checks the target, role and optional group.
func (c Config) Validate() error {
	queue, err := arn.Parse(c.QueueARN)
	if err != nil || queue.Service != "sqs" || queue.Region == "" || queue.AccountID == "" || !queueName.MatchString(queue.Resource) {
		return &ConfigError{Field: "QueueARN", Reason: "requires a standard SQS queue ARN"}
	}
	role, err := arn.Parse(c.RoleARN)
	if err != nil || role.Service != "iam" || role.Region != "" || role.AccountID == "" || !strings.HasPrefix(role.Resource, "role/") || len(role.Resource) <= len("role/") {
		return &ConfigError{Field: "RoleARN", Reason: "requires an IAM role ARN"}
	}
	if c.Group != "" && !scheduleName.MatchString(c.Group) {
		return &ConfigError{Field: "Group", Reason: "requires a schedule group name"}
	}
	return nil
}

// Scheduler is the application port for one-time delivery.
type Scheduler interface {
	Schedule(ctx context.Context, name string, when time.Time, payload any) (string, error)
	Cancel(ctx context.Context, name string) error
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client schedules deliveries in its configured group.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	wrap    core.Middleware
}

// New configures a scheduler without making a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.Group == "" {
		cfg.Group = DefaultConfig().Group
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg, wrap: deps.Wrap}, nil
}

// Raw returns the native client for provisioning and advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Schedule sends a JSON payload at or after the requested instant, returning
// the schedule name on success. AWS removes the one-time schedule after completion.
func (c *Client) Schedule(ctx context.Context, name string, when time.Time, payload any) (string, error) {
	if !scheduleName.MatchString(name) {
		return "", &ConfigError{Field: "Name", Reason: "requires a schedule name"}
	}
	if !when.After(time.Now()) || roundedSecond(when).UTC().Year() > 9999 {
		return "", &ConfigError{Field: "When", Reason: "requires a future timestamp"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", errors.Join(core.ErrInvalidInput, err)
	}
	if len(body) > maxPayloadBytes {
		return "", &ConfigError{Field: "Payload", Reason: "exceeds the configured delivery size limit"}
	}
	request := &sdk.CreateScheduleInput{
		Name: aws.String(name), GroupName: aws.String(c.cfg.Group),
		ScheduleExpression:         aws.String(atExpression(when)),
		ScheduleExpressionTimezone: aws.String("UTC"),
		ActionAfterCompletion:      types.ActionAfterCompletionDelete,
		FlexibleTimeWindow:         &types.FlexibleTimeWindow{Mode: types.FlexibleTimeWindowModeOff},
		Target: &types.Target{
			Arn: aws.String(c.cfg.QueueARN), RoleArn: aws.String(c.cfg.RoleARN), Input: aws.String(string(body)),
		},
	}
	return core.Call(ctx, c.session, c.wrap, "create schedule", name, func(ctx context.Context) (string, error) {
		if _, err := c.native.CreateSchedule(ctx, request); err != nil {
			return "", err
		}
		return name, nil
	})
}

func atExpression(when time.Time) string {
	return "at(" + roundedSecond(when).UTC().Format("2006-01-02T15:04:05") + ")"
}

func roundedSecond(when time.Time) time.Time {
	if when.Nanosecond() != 0 {
		return when.Truncate(time.Second).Add(time.Second)
	}
	return when
}

// Cancel deletes a schedule by name. An absent schedule is already canceled.
// A delivery that has already started may still reach the queue.
func (c *Client) Cancel(ctx context.Context, name string) error {
	if !scheduleName.MatchString(name) {
		return &ConfigError{Field: "Name", Reason: "requires a schedule name"}
	}
	_, err := core.Call(ctx, c.session, c.wrap, "cancel schedule", name, func(ctx context.Context) (struct{}, error) {
		_, err := c.native.DeleteSchedule(ctx, &sdk.DeleteScheduleInput{Name: aws.String(name), GroupName: aws.String(c.cfg.Group)})
		return struct{}{}, err
	})
	if errors.Is(err, core.ErrNotFound) {
		return nil
	}
	return err
}
