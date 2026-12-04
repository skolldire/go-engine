package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/skolldire/go-engine/aws/core"
)

type permanentError struct{ error }

func (e permanentError) Unwrap() error { return e.error }

// Permanent marks a failure that cannot succeed on redelivery.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanentError{err}
}

// IsPermanent reports whether a delivery failure was marked permanent.
func IsPermanent(err error) bool {
	var target permanentError
	return errors.As(err, &target)
}

// RunHandler isolates a handler panic without disclosing its payload.
func RunHandler[T any](ctx context.Context, message T, handler func(context.Context, T) error) (err error) {
	completed := false
	defer func() {
		if !completed {
			_ = recover()
			err = errors.New("message handler panicked")
		}
	}()
	err = handler(ctx, message)
	completed = true
	return err
}

// Envelope selects the wire format of a JSON delivery.
type Envelope string

// Supported delivery envelope formats.
const (
	Direct      Envelope = ""
	SNS         Envelope = "sns"
	S3          Envelope = "s3"
	EventBridge Envelope = "eventbridge"
)

// Validate reports unsupported envelope modes before a consumer receives messages.
func (e Envelope) Validate() error {
	switch e {
	case Direct, SNS, S3, EventBridge:
		return nil
	default:
		return &ConfigError{"Envelope", "must be direct, sns, s3 or eventbridge"}
	}
}

// DecodeJSON converts a wire delivery while preserving its transport metadata.
func DecodeJSON[T any](message Message[[]byte], mode Envelope) (Message[T], error) {
	result := Message[T]{ID: message.ID, Attributes: message.Attributes, ReceiveCount: message.ReceiveCount}
	payload := message.Body
	var err error
	switch mode {
	case Direct:
	case SNS:
		var data struct {
			Type, TopicArn, MessageID string
			Message                   *string
			MessageAttributes         map[string]struct{ Type, Value string }
		}
		err = json.Unmarshal(payload, &data)
		arn := strings.SplitN(data.TopicArn, ":", 6)
		if err == nil && (data.Type != "Notification" || len(arn) != 6 || arn[0] != "arn" || arn[2] != "sns" || arn[3] == "" || arn[4] == "" || arn[5] == "" || data.Message == nil) {
			err = errors.New("invalid SNS notification")
		}
		if err == nil {
			payload = []byte(*data.Message)
			result.Attributes = copyHeaders(result.Attributes)
			result.Attributes["go-engine.sns.topic-arn"] = data.TopicArn
			if data.MessageID != "" {
				result.Attributes["go-engine.sns.message-id"] = data.MessageID
			}
			if len(data.MessageAttributes) > 0 {
				for key, attr := range data.MessageAttributes {
					if strings.HasPrefix(attr.Type, "String") {
						if _, exists := result.Attributes[key]; !exists {
							result.Attributes[key] = attr.Value
						}
					}
				}
			}
		}
	case S3:
		var data struct {
			Records []struct {
				EventSource string
				S3          struct {
					Bucket struct{ Name string }
					Object struct{ Key string }
				}
			}
		}
		err = json.Unmarshal(payload, &data)
		if err == nil && len(data.Records) == 0 {
			err = errors.New("missing S3 records")
		}
		for _, record := range data.Records {
			if record.EventSource != "aws:s3" || record.S3.Bucket.Name == "" || record.S3.Object.Key == "" {
				err = errors.New("invalid S3 record")
				break
			}
		}
	case EventBridge:
		var data struct {
			ID, Source string
			DetailType string `json:"detail-type"`
			Detail     json.RawMessage
		}
		err = json.Unmarshal(payload, &data)
		if err == nil && (data.ID == "" || data.Source == "" || data.DetailType == "" || len(data.Detail) == 0) {
			err = errors.New("invalid EventBridge event")
		}
		payload = data.Detail
		if err == nil {
			result.Attributes = copyHeaders(result.Attributes)
			result.Attributes["go-engine.eventbridge.id"] = data.ID
			result.Attributes["go-engine.eventbridge.source"] = data.Source
			result.Attributes["go-engine.eventbridge.detail-type"] = data.DetailType
		}
		if err == nil && strings.HasPrefix(strings.TrimSpace(string(payload)), "{") {
			var object map[string]json.RawMessage
			err = json.Unmarshal(payload, &object)
			if carrier, ok := object["_go_engine_headers"]; err == nil && ok {
				var headers map[string]string
				err = json.Unmarshal(carrier, &headers)
				if err == nil {
					for key, value := range headers {
						if _, exists := result.Attributes[key]; !exists {
							result.Attributes[key] = value
						}
					}
					delete(object, "_go_engine_headers")
					payload, err = json.Marshal(object)
				}
			}
		}
	default:
		err = fmt.Errorf("unknown delivery envelope %q", mode)
	}
	if err == nil {
		err = json.Unmarshal(payload, &result.Body)
	}
	if err != nil {
		return result, Permanent(errors.Join(core.ErrInvalidInput, err))
	}
	return result, nil
}

func copyHeaders(headers map[string]string) map[string]string {
	if headers == nil {
		return make(map[string]string)
	}
	return maps.Clone(headers)
}
