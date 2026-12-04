package llm

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type localSchemaLoader struct{}

func (localSchemaLoader) Load(string) (any, error) {
	return nil, errors.New("external schema locations are disabled")
}

func schemaValue(raw json.RawMessage) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil || !json.Valid(raw) {
		return nil, ErrInvalidResponse
	}
	return value, nil
}

func compileSchema(raw json.RawMessage) (*jsonschema.Schema, error) {
	value, err := schemaValue(raw)
	bad := &ConfigError{"schema", "requires a valid self-contained JSON Schema"}
	if err != nil {
		return nil, bad
	}
	const uri = "https://go-engine.invalid/schema"
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(localSchemaLoader{})
	if err := compiler.AddResource(uri, value); err != nil {
		return nil, bad
	}
	schema, err := compiler.Compile(uri)
	if err != nil {
		return nil, bad
	}
	return schema, nil
}

func enforceSchema(schema *jsonschema.Schema, raw json.RawMessage) error {
	value, err := schemaValue(raw)
	if err != nil || schema.Validate(value) != nil {
		return ErrInvalidResponse
	}
	return nil
}
