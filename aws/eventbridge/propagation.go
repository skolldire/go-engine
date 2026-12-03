package eventbridge

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/skolldire/go-engine/aws/core"
)

const detailHeaders = "_go_engine_headers"

func injectDetail(detail []byte, headers map[string]string) ([]byte, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(detail, &object); err != nil {
		return nil, err
	}
	if _, exists := object[detailHeaders]; exists {
		return nil, &ConfigError{Field: "Detail", Reason: detailHeaders + " is reserved for propagation"}
	}
	carrier, err := json.Marshal(headers)
	if err != nil {
		return nil, err
	}
	object[detailHeaders] = carrier
	return json.Marshal(object)
}

// DecodeDetail decodes the original detail and optionally restores its message context.
func DecodeDetail[T any](ctx context.Context, detail json.RawMessage, extract func(context.Context, map[string]string) context.Context) (context.Context, T, error) {
	var value T
	var object map[string]json.RawMessage
	if err := json.Unmarshal(detail, &object); err != nil {
		return ctx, value, errors.Join(core.ErrInvalidInput, err)
	}
	if object == nil {
		return ctx, value, core.ErrInvalidInput
	}
	if carrier, exists := object[detailHeaders]; exists {
		var headers map[string]string
		if err := json.Unmarshal(carrier, &headers); err != nil {
			return ctx, value, errors.Join(core.ErrInvalidInput, err)
		}
		delete(object, detailHeaders)
		var err error
		detail, err = json.Marshal(object)
		if err != nil {
			return ctx, value, err
		}
		if extract != nil && len(headers) > 0 {
			ctx = extract(ctx, headers)
		}
	}
	if err := json.Unmarshal(detail, &value); err != nil {
		var zero T
		return ctx, zero, errors.Join(core.ErrInvalidInput, err)
	}
	return ctx, value, nil
}
