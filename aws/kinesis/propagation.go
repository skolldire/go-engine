package kinesis

import (
	"bytes"
	"encoding/json"
)

const recordMarker = "_go_engine_kinesis_v1"

type recordEnvelope struct {
	Headers map[string]string `json:"headers"`
	Value   json.RawMessage   `json:"value"`
}

func encodeRecord(payload []byte, headers map[string]string) ([]byte, error) {
	if len(headers) == 0 {
		return payload, nil
	}
	return json.Marshal(map[string]recordEnvelope{recordMarker: {Headers: headers, Value: payload}})
}

func splitRecord(payload []byte) ([]byte, map[string]string, error) {
	if !bytes.HasPrefix(bytes.TrimSpace(payload), []byte("{")) {
		return payload, nil, nil
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		return nil, nil, err
	}
	body, exists := object[recordMarker]
	if !exists || len(object) != 1 {
		return payload, nil, nil
	}
	var envelope recordEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, nil, err
	}
	if len(envelope.Value) == 0 || len(envelope.Headers) == 0 {
		return nil, nil, ErrInvalidRecord
	}
	return envelope.Value, envelope.Headers, nil
}
