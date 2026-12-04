// Package yaml is a strict YAML source for config.
package yaml

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	yamlv3 "go.yaml.in/yaml/v3"

	"github.com/skolldire/go-engine/config"
)

const maxExpandedNodes = 100_000

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// Path is opened in FS; with a Reader it only names the source.
	Path string `mapstructure:"path" json:"path"`
	// MaxBytes bounds the raw file, enforced while reading.
	MaxBytes int64 `mapstructure:"max_bytes" json:"max_bytes"`
	// Required makes a missing file an error. When false, only
	// fs.ErrNotExist is tolerated.
	Required bool `mapstructure:"required" json:"required"`
}

// Dependencies takes exactly one of FS or Reader.
type Dependencies struct {
	// FS is the caller-supplied filesystem; the source does not select a global directory.
	FS fs.FS
	// Reader supplies reader for Dependencies; the enclosing type defines validation and ownership.
	Reader func(context.Context) (io.ReadCloser, error)
}

// Source implements config.Source and fmt.Stringer.
type Source struct {
	cfg  Config
	deps Dependencies
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{MaxBytes: 1 << 20, Required: true} }

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (c Config) Validate() error {
	if c.Path == "" {
		return &config.ConfigError{Field: "path", Reason: "must be nonempty"}
	}
	if c.MaxBytes <= 0 {
		return &config.ConfigError{Field: "max_bytes", Reason: "must be positive"}
	}
	return nil
}

// New validates and stores; it performs no I/O.
func New(cfg Config, deps Dependencies) (config.Source, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.FS != nil {
		if v := reflect.ValueOf(deps.FS); v.Kind() == reflect.Pointer && v.IsNil() {
			return nil, &config.ConfigError{Field: "fs", Reason: "nil filesystem"}
		}
	}
	if (deps.FS == nil) == (deps.Reader == nil) {
		return nil, &config.ConfigError{Field: "dependencies", Reason: "exactly one FS or Reader required"}
	}
	if deps.FS != nil && !fs.ValidPath(cfg.Path) {
		return nil, &config.ConfigError{Field: "path", Reason: "invalid filesystem path"}
	}
	return &Source{cfg: cfg, deps: deps}, nil
}

// String returns the underlying profile name without normalization.
func (s *Source) String() string {
	if s == nil {
		return "yaml"
	}
	return "yaml:" + s.cfg.Path
}

// Load loads the explicit source using ctx and returns its document or original I/O/parse cause; it performs no global configuration lookup.
func (s *Source) Load(ctx context.Context) (document config.Document, err error) {
	if ctx == nil {
		return nil, config.ErrNilContext
	}
	if s == nil || s.cfg.MaxBytes <= 0 || (s.deps.FS == nil && s.deps.Reader == nil) {
		return nil, &config.ConfigError{Field: "yaml", Reason: "source must be initialized"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var reader io.ReadCloser
	if s.deps.Reader != nil {
		reader, err = s.deps.Reader(ctx)
	} else {
		reader, err = s.deps.FS.Open(s.cfg.Path)
	}
	if err != nil {
		if !s.cfg.Required && errors.Is(err, fs.ErrNotExist) {
			return config.Document{}, nil
		}
		return nil, fmt.Errorf("open %s: %w", s, err)
	}
	if reader == nil || (reflect.ValueOf(reader).Kind() == reflect.Pointer && reflect.ValueOf(reader).IsNil()) {
		return nil, &config.ConfigError{Field: s.cfg.Path, Reason: "nil reader from " + s.String()}
	}
	defer func() {
		if closeErr := reader.Close(); closeErr != nil {
			document = nil
			err = errors.Join(err, fmt.Errorf("close %s: %w", s, closeErr))
		}
	}()
	raw, readErr := io.ReadAll(&boundedReader{ctx: ctx, reader: reader, remaining: s.cfg.MaxBytes})
	if readErr != nil {
		return nil, fmt.Errorf("read %s: %w", s, readErr)
	}
	document, failure := parse(raw)
	if failure != nil {
		return nil, failure.describe(s)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return document, nil
}

type boundedReader struct {
	ctx       context.Context
	reader    io.Reader
	remaining int64
}

func (r *boundedReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if r.remaining == 0 {
		var extra [1]byte
		n, err := r.reader.Read(extra[:])
		if n > 0 {
			return 0, config.ErrLimitExceeded
		}
		return 0, err
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.reader.Read(p)
	r.remaining -= int64(n)
	return n, err
}

type failure struct {
	path         string
	line, column int
	reason       string
	limit        bool
}

func (f *failure) describe(s *Source) error {
	field := f.path
	if field == "" {
		field = s.cfg.Path
	}
	reason := f.reason
	if f.line > 0 {
		reason += " at line " + strconv.Itoa(f.line)
		if f.column > 0 {
			reason += " column " + strconv.Itoa(f.column)
		}
	}
	reason += " from " + s.String()
	if f.limit {
		return fmt.Errorf("%s: %s: %w", field, reason, config.ErrLimitExceeded)
	}
	return &config.ConfigError{Field: field, Reason: reason}
}

func at(n *yamlv3.Node, path, reason string) *failure {
	return &failure{path: path, line: n.Line, column: n.Column, reason: reason}
}

func parse(raw []byte) (document config.Document, fail *failure) {
	if !utf8.Valid(raw) {
		return nil, &failure{reason: "invalid YAML Unicode"}
	}
	defer func() {
		if recover() != nil {
			document, fail = nil, &failure{reason: "invalid YAML"}
		}
	}()
	decoder := yamlv3.NewDecoder(bytes.NewReader(raw))
	var first yamlv3.Node
	if err := decoder.Decode(&first); err != nil {
		if errors.Is(err, io.EOF) {
			return config.Document{}, nil
		}
		return nil, syntax(err)
	}
	var second yamlv3.Node
	switch err := decoder.Decode(&second); {
	case err == nil:
		return nil, &failure{line: second.Line, column: second.Column, reason: "multiple YAML documents"}
	case !errors.Is(err, io.EOF):
		return nil, syntax(err)
	}
	root := &first
	if root.Kind == yamlv3.DocumentNode {
		if len(root.Content) != 1 {
			return config.Document{}, nil
		}
		root = root.Content[0]
	}
	c := &converter{active: map[*yamlv3.Node]bool{}}
	if root.Kind == yamlv3.ScalarNode && root.ShortTag() == "!!null" && root.Style&yamlv3.TaggedStyle == 0 {
		return config.Document{}, nil
	}
	if root.Kind != yamlv3.MappingNode {
		return nil, at(root, "", "YAML root must be a mapping")
	}
	object, fail := c.mapping(root, "")
	if fail != nil {
		return nil, fail
	}
	return config.Document(object), nil
}

func syntax(err error) *failure {
	f := &failure{reason: "invalid YAML"}
	text := err.Error()
	if i := strings.Index(text, "line "); i >= 0 {
		digits := text[i+len("line "):]
		end := 0
		for end < len(digits) && digits[end] >= '0' && digits[end] <= '9' {
			end++
		}
		if n, convErr := strconv.Atoi(digits[:end]); convErr == nil {
			f.line = n
		}
	}
	return f
}

type converter struct {
	nodes  int
	active map[*yamlv3.Node]bool
}

func (c *converter) count(n *yamlv3.Node, path string) *failure {
	c.nodes++
	if c.nodes > maxExpandedNodes {
		f := at(n, path, "YAML expands to more than "+strconv.Itoa(maxExpandedNodes)+" nodes")
		f.limit = true
		return f
	}
	return nil
}

func (c *converter) resolve(n *yamlv3.Node, path string) (*yamlv3.Node, *failure) {
	if n.Kind != yamlv3.AliasNode {
		return n, nil
	}
	if n.Alias == nil || c.active[n.Alias] {
		return nil, at(n, path, "recursive YAML alias")
	}
	return n.Alias, nil
}

func (c *converter) value(n *yamlv3.Node, path string) (any, *failure) {
	if fail := c.count(n, path); fail != nil {
		return nil, fail
	}
	target, fail := c.resolve(n, path)
	if fail != nil {
		return nil, fail
	}
	switch target.Kind {
	case yamlv3.MappingNode:
		return c.mapping(target, path)
	case yamlv3.SequenceNode:
		if target.ShortTag() != "!!seq" {
			return nil, at(n, path, "YAML tag not allowed")
		}
		c.active[target] = true
		defer delete(c.active, target)
		list := make([]any, 0, len(target.Content))
		for i, item := range target.Content {
			v, fail := c.value(item, path+"["+strconv.Itoa(i)+"]")
			if fail != nil {
				return nil, fail
			}
			list = append(list, v)
		}
		return list, nil
	case yamlv3.ScalarNode:
		return scalar(target, n, path)
	}
	return nil, at(n, path, "unsupported YAML node")
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func (c *converter) mapping(n *yamlv3.Node, path string) (map[string]any, *failure) {
	if n.ShortTag() != "!!map" {
		return nil, at(n, path, "YAML tag not allowed")
	}
	c.active[n] = true
	defer delete(c.active, n)
	out := make(map[string]any, len(n.Content)/2)
	var merge *yamlv3.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		keyNode, valueNode := n.Content[i], n.Content[i+1]
		if fail := c.count(keyNode, path); fail != nil {
			return nil, fail
		}
		if keyNode.Kind == yamlv3.ScalarNode && keyNode.ShortTag() == "!!merge" {
			if merge != nil {
				return nil, at(keyNode, join(path, "<<"), "duplicate YAML key")
			}
			merge = valueNode
			continue
		}
		target, fail := c.resolve(keyNode, path)
		if fail != nil {
			return nil, fail
		}
		if target.Kind != yamlv3.ScalarNode || !stringLike(target) {
			return nil, at(keyNode, path, "YAML key must be a string")
		}
		key := target.Value
		field := join(path, key)
		if _, exists := out[key]; exists {
			return nil, at(keyNode, field, "duplicate YAML key")
		}
		v, fail := c.value(valueNode, field)
		if fail != nil {
			return nil, fail
		}
		out[key] = v
	}
	if merge == nil {
		return out, nil
	}
	field := join(path, "<<")
	if fail := c.count(merge, field); fail != nil {
		return nil, fail
	}
	target, fail := c.resolve(merge, field)
	if fail != nil {
		return nil, fail
	}
	sources := []*yamlv3.Node{merge}
	if target.Kind == yamlv3.SequenceNode {
		sources = target.Content
	}
	for _, source := range sources {
		resolved, fail := c.resolve(source, field)
		if fail != nil {
			return nil, fail
		}
		if resolved.Kind != yamlv3.MappingNode {
			return nil, at(source, field, "YAML merge value must be a mapping or a list of mappings")
		}
		merged, fail := c.mapping(resolved, path)
		if fail != nil {
			return nil, fail
		}
		for key, v := range merged {
			if _, exists := out[key]; !exists {
				out[key] = v
			}
		}
	}
	return out, nil
}

func stringLike(n *yamlv3.Node) bool {
	switch n.ShortTag() {
	case "!!str":
		return true
	case "!!timestamp":
		return n.Style&yamlv3.TaggedStyle == 0
	}
	return false
}

func scalar(target, position *yamlv3.Node, path string) (any, *failure) {
	if stringLike(target) {
		return target.Value, nil
	}
	text := target.Value
	switch target.ShortTag() {
	case "!!merge":
		return text, nil
	case "!!null":
		switch text {
		case "", "~", "null", "Null", "NULL":
			return nil, nil
		}
		return nil, at(position, path, "invalid YAML null")
	case "!!bool":
		switch text {
		case "true", "True", "TRUE":
			return true, nil
		case "false", "False", "FALSE":
			return false, nil
		}
		return nil, at(position, path, "invalid YAML boolean")
	case "!!int":
		if canonicalInt(text) {
			return json.Number(text), nil
		}
		var v any
		if err := target.Decode(&v); err == nil {
			switch i := v.(type) {
			case int:
				return json.Number(strconv.FormatInt(int64(i), 10)), nil
			case int64:
				return json.Number(strconv.FormatInt(i, 10)), nil
			case uint64:
				return json.Number(strconv.FormatUint(i, 10)), nil
			}
		}
		return nil, at(position, path, "invalid YAML integer")
	case "!!float":
		lower := strings.ToLower(text)
		if strings.Contains(lower, "inf") || strings.Contains(lower, "nan") {
			return nil, at(position, path, "non-finite YAML number")
		}
		if number := decimal(text); json.Valid([]byte(number)) {
			return json.Number(number), nil
		}
		var v any
		if err := target.Decode(&v); err == nil {
			if f, ok := v.(float64); ok {
				if number := strconv.FormatFloat(f, 'g', -1, 64); json.Valid([]byte(number)) {
					return json.Number(number), nil
				}
			}
		}
		return nil, at(position, path, "invalid YAML number")
	}
	return nil, at(position, path, "YAML tag not allowed")
}

func canonicalInt(text string) bool {
	digits := strings.TrimPrefix(text, "-")
	if digits == "" || len(digits) > 18 || (len(digits) > 1 && digits[0] == '0') || text == "-0" {
		return false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
	}
	return true
}

func decimal(text string) string {
	s := strings.ReplaceAll(text, "_", "")
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	} else {
		s = strings.TrimPrefix(s, "+")
	}
	mantissa, exponent := s, ""
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa, exponent = s[:i], "e"+strings.TrimPrefix(s[i+1:], "+")
	}
	whole, fraction, dotted := strings.Cut(mantissa, ".")
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	out := sign + whole
	if dotted && fraction != "" {
		out += "." + fraction
	}
	return out + exponent
}
