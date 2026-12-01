package validation

import (
	"errors"
	"strings"
	"testing"
)

func TestInvalidConfig(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	var configError *ConfigError
	err := (Config{}).Validate()
	if !errors.Is(err, ErrInvalidConfig) || !errors.As(err, &configError) || configError.Field != "FieldNames" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func FuzzStruct(f *testing.F) {
	f.Add("email", "required", "")
	f.Add("password", "min", "12")
	f.Fuzz(func(t *testing.T, path, rule, parameter string) {
		failure := Errors{{Path: path, Rule: rule, Param: parameter}}
		if got := failure.Error(); !strings.HasPrefix(got, "validation failed: "+path+" ("+rule) {
			t.Fatalf("unexpected field error: %q", got)
		}
	})
}
