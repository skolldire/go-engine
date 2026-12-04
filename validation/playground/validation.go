package playground

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/skolldire/go-engine/validation"
)

// Validator is safe for concurrent use and meant to be reused: the library
// caches what it learns about each struct type.
type Validator struct {
	lib            *validator.Validate
	goNames        bool
	requiredStruct bool
}

// New builds a Validator and registers deps.Rules. A rule that cannot be
// registered is an error here, at construction, so that a struct tag never
// refers to a rule that silently does not exist.
func New(cfg validation.Config, deps validation.Dependencies) (*Validator, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	lib := validator.New(validator.WithRequiredStructEnabled())
	if cfg.FieldNames == "json" {
		lib.RegisterTagNameFunc(jsonName)
	}
	for _, name := range sortedNames(deps.Rules) {
		rule := deps.Rules[name]
		if !validRuleName(name) {
			return nil, fmt.Errorf("%w: name must be letters, digits, '_' or '-'", validation.ErrInvalidRule)
		}
		if rule == nil {
			return nil, fmt.Errorf("%w: %s is nil", validation.ErrInvalidRule, name)
		}
		if known(lib, name) {
			return nil, fmt.Errorf("%w: %s is a built-in rule", validation.ErrInvalidRule, name)
		}
		if err := lib.RegisterValidationCtx(name, adapt(rule)); err != nil {
			return nil, fmt.Errorf("%w: %s cannot be registered", validation.ErrInvalidRule, name)
		}
	}
	return &Validator{lib: lib, goNames: cfg.FieldNames == "go", requiredStruct: cfg.RequiredStruct}, nil
}

func jsonName(field reflect.StructField) string {
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

func sortedNames(rules map[string]validation.Rule) []string {
	names := make([]string, 0, len(rules))
	for name := range rules {
		names = append(names, name)
	}
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	return names
}

func validRuleName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

const undefinedRule = "Undefined validation function"

func known(lib *validator.Validate, name string) (taken bool) {
	defer func() {
		if r := recover(); r != nil {
			message, _ := r.(string)
			taken = !strings.HasPrefix(message, undefinedRule)
		}
	}()
	_ = lib.Var("", name)
	return true
}

type call struct {
	ctx    context.Context
	inRule bool
}

type callKey struct{}

func adapt(rule validation.Rule) validator.FuncCtx {
	return func(ctx context.Context, fl validator.FieldLevel) bool {
		c, _ := ctx.Value(callKey{}).(*call)
		if c == nil {
			return rule(ctx, fl.Field().Interface(), fl.Param())
		}
		c.inRule = true
		ok := rule(c.ctx, fl.Field().Interface(), fl.Param())
		c.inRule = false
		return ok
	}
}

// Struct validates value against its `validate` tags. It returns nil, an
// Errors listing the failed rules, or an error matching ErrNilContext or
// ErrInvalidCall.
func (v *Validator) Struct(ctx context.Context, value any) (err error) {
	if ctx == nil {
		return validation.ErrNilContext
	}
	if v == nil || v.lib == nil {
		return fmt.Errorf("%w: validator must come from New", validation.ErrInvalidCall)
	}
	if value == nil {
		return fmt.Errorf("%w: nil value", validation.ErrInvalidCall)
	}
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return fmt.Errorf("%w: nil pointer", validation.ErrInvalidCall)
		}
		rv = rv.Elem()
	}
	isStruct := rv.Kind() == reflect.Struct
	collection := rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array || rv.Kind() == reflect.Map
	if !isStruct && (v.requiredStruct || !collection) {
		return fmt.Errorf("%w: value must be a struct or a pointer to one", validation.ErrInvalidCall)
	}
	c := &call{ctx: ctx}
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if c.inRule {
			panic(r)
		}
		err = usageError(r)
	}()
	inner := context.WithValue(ctx, callKey{}, c)
	var failure error
	if isStruct {
		failure = v.lib.StructCtx(inner, rv.Interface())
	} else {
		failure = v.lib.VarCtx(inner, rv.Interface(), "dive")
	}
	if failure == nil {
		return nil
	}
	var failed validator.ValidationErrors
	if !errors.As(failure, &failed) {
		return fmt.Errorf("%w: value cannot be validated", validation.ErrInvalidCall)
	}
	root := ""
	if isStruct && rv.Type().Name() != "" {
		root = rv.Type().Name() + "."
	}
	out := make(validation.Errors, 0, len(failed))
	for _, fe := range failed {
		path := fe.Namespace()
		if v.goNames {
			path = fe.StructNamespace()
		}
		out = append(out, validation.FieldError{Path: strings.TrimPrefix(path, root), Rule: fe.Tag(), Param: fe.Param()})
	}
	return out
}

func usageError(r any) error {
	if message, ok := r.(string); ok && (strings.HasPrefix(message, undefinedRule) || strings.HasPrefix(message, "Invalid validation tag on field")) {
		return fmt.Errorf("%w: %s", validation.ErrInvalidCall, message)
	}
	return fmt.Errorf("%w: a validate tag is malformed or does not apply to its field type", validation.ErrInvalidCall)
}
