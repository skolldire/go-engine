// Command confmigrate converts legacy configuration section structure. It does
// not translate adapter fields or read configuration implicitly. See README.md.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"go.yaml.in/yaml/v3"
)

type section struct {
	old, name string
	multiple  bool
}

// sectionMappings is the verified D57 provider/engine section convention.
var sectionMappings = []section{
	{"redis_clients", "redis", true}, {"memcached_clients", "memcached", true}, {"mongodb_clients", "mongodb", true},
	{"sqlc_clients", "sql", true}, {"sql_clients", "gorm", true}, {"kafka", "kafka", true}, {"rabbitmq_clients", "rabbitmq", true},
	{"grpc_client", "grpc_client", true}, {"grpc_server", "grpc_server", false}, {"rest", "httpclient", true}, {"aws", "aws", false},
	{"s3_clients", "s3", true}, {"sqs_clients", "sqs", true}, {"sns_clients", "sns", true}, {"ses_clients", "ses", true},
	{"ssm_clients", "ssm", true}, {"dynamo_clients", "dynamodb", true}, {"cognito", "auth_jwt", false}, {"telemetry", "telemetry", false},
	{"router", "router", false}, {"log", "logging", false}, {"health", "health", false},
}

// fieldMappings is deliberately empty: adapter lots supply reviewed field maps.
var fieldMappings = map[string]map[string]string{"sql": {"max_open_connections": "max_open", "max_idle_connections": "max_idle", "conn_max_lifetime": "max_lifetime", "conn_max_idle_time": "max_idle_time", "timeout": "operation_timeout"}}
var instanceName = regexp.MustCompile(`^[a-z0-9_-]+$`)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, diagnostics io.Writer) int {
	flags := flag.NewFlagSet("confmigrate", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	destination := flags.String("o", "", "output file (never the input)")
	check := flags.Bool("check", false, "report whether changes are needed without writing")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(diagnostics, "usage: confmigrate [-check] [-o output] input.yaml")
		return 2
	}
	input := flags.Arg(0)
	if *destination != "" {
		a, _ := filepath.Abs(input)
		b, _ := filepath.Abs(*destination)
		ai, ae := os.Stat(input)
		bi, be := os.Stat(*destination)
		if a == b || ae == nil && be == nil && os.SameFile(ai, bi) {
			_, _ = fmt.Fprintln(diagnostics, "output must differ from input")
			return 1
		}
	}
	f, err := os.DirFS(filepath.Dir(input)).Open(filepath.Base(input))
	if err != nil {
		_, _ = fmt.Fprintln(diagnostics, "cannot open input")
		return 1
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if err != nil || len(data) > 1<<20 {
		_, _ = fmt.Fprintln(diagnostics, "input exceeds read budget or cannot be read")
		return 1
	}
	converted, changed, err := convert(data, diagnostics)
	if err != nil {
		_, _ = fmt.Fprintln(diagnostics, err)
		return 1
	}
	if *check {
		if changed {
			return 1
		}
		return 0
	}
	if *destination != "" {
		if err := os.WriteFile(*destination, converted, 0600); err != nil {
			_, _ = fmt.Fprintln(diagnostics, "cannot write output")
			return 1
		}
		return 0
	}
	if _, err := out.Write(converted); err != nil {
		return 1
	}
	return 0
}

func convert(data []byte, report io.Writer) ([]byte, bool, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&doc); err != nil {
		return nil, false, errors.New("invalid YAML document")
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, false, errors.New("exactly one YAML document is required")
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, false, errors.New("root must be a map")
	}
	root := doc.Content[0]
	seen := map[string]bool{}
	changed := false
	for i := 0; i < len(root.Content); i += 2 {
		k := root.Content[i]
		if k.Tag != "!!str" || seen[k.Value] {
			return nil, false, errors.New("duplicate or non-string section")
		}
		seen[k.Value] = true
	}
	for i := 0; i < len(root.Content); i += 2 {
		key, val := root.Content[i], root.Content[i+1]
		var rule *section
		for j := range sectionMappings {
			s := &sectionMappings[j]
			if key.Value == s.old || key.Value == s.name {
				rule = s
				break
			}
		}
		if rule == nil {
			known := false
			for _, s := range sectionMappings {
				known = known || key.Value == s.name
			}
			if !known {
				_, _ = fmt.Fprintln(report, "unknown section retained:", key.Value)
			}
			continue
		}
		if key.Value != rule.name && seen[rule.name] {
			return nil, false, fmt.Errorf("section collision: %s", rule.name)
		}
		moved := key.Value != rule.name
		if rule.multiple {
			if val.Kind == yaml.AliasNode {
				return nil, false, fmt.Errorf("section alias cannot be restructured: %s", rule.old)
			}
			if val.Kind == yaml.MappingNode && mapValue(val, "instances") != nil {
				if len(val.Content) != 2 {
					return nil, false, fmt.Errorf("mixed instances structure: %s", rule.old)
				}
				if err := validateInstances(mapValue(val, "instances")); err != nil {
					return nil, false, fmt.Errorf("%s: %w", rule.old, err)
				}
			} else {
				instances := val
				if rule.old == "kafka" {
					instances = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{scalar("default"), val}}
					_, _ = fmt.Fprintln(report, "single Kafka configuration moved to kafka.instances.default")
				} else if val.Kind == yaml.SequenceNode {
					instances = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", HeadComment: val.HeadComment, FootComment: val.FootComment}
					for _, item := range val.Content {
						if item.Kind != yaml.MappingNode || len(item.Content) != 2 {
							return nil, false, fmt.Errorf("instance list entries must contain one name: %s", rule.old)
						}
						instances.Content = append(instances.Content, item.Content...)
					}
				} else if val.Kind != yaml.MappingNode {
					_, _ = fmt.Fprintln(report, "legacy singular form was ignored:", rule.old)
					return nil, false, fmt.Errorf("expected instance map or list: %s", rule.old)
				}
				if err := validateInstances(instances); err != nil {
					return nil, false, fmt.Errorf("%s: %w", rule.old, err)
				}
				val = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{scalar("instances"), instances}}
				root.Content[i+1] = val
				moved = true
			}
		}
		if rule.name == "sql" {
			fieldChanged, err := convertSQLInstances(mapValue(val, "instances"), report)
			if err != nil {
				return nil, false, err
			}
			moved = moved || fieldChanged
		}
		if moved {
			_, _ = fmt.Fprintln(report, "converted section:", rule.old)
			key.Value = rule.name
			changed = true
		}
	}
	awsChanged, err := nestAWS(root, report)
	if err != nil {
		return nil, false, err
	}
	changed = changed || awsChanged
	// Nodes are moved rather than decoded into values, preserving anchor identity.
	// Verify aliases by pointer without descending into them (cycles are legal).
	anchors := map[*yaml.Node]bool{}
	var aliases []*yaml.Node
	var walk func(*yaml.Node, int) error
	walk = func(n *yaml.Node, depth int) error {
		if depth > 128 {
			return errors.New("YAML nesting limit exceeded")
		}
		if n.Kind == yaml.AliasNode {
			aliases = append(aliases, n)
			return nil
		}
		anchors[n] = true
		for _, c := range n.Content {
			if err := walk(c, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(&doc, 0); err != nil {
		return nil, false, err
	}
	for _, a := range aliases {
		if !anchors[a.Alias] {
			_, _ = fmt.Fprintln(report, "broken alias after conversion")
			return nil, false, errors.New("broken YAML alias")
		}
	}
	if len(aliases) > 0 && changed {
		_, _ = fmt.Fprintln(report, "anchors and aliases retained after section moves")
	}

	if !changed {
		return append([]byte(nil), data...), false, nil
	}
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, false, errors.New("cannot encode YAML")
	}
	if err := enc.Close(); err != nil {
		return nil, false, err
	}
	return out.Bytes(), true, nil
}
func scalar(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
func mapValue(n *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}
func validateInstances(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return errors.New("instances must be a map")
	}
	seen := map[string]bool{}
	for i := 0; i < len(n.Content); i += 2 {
		k := n.Content[i]
		if k.Tag != "!!str" || !instanceName.MatchString(k.Value) {
			return errors.New("invalid instance name (expected lower-case segment)")
		}
		if seen[k.Value] {
			return errors.New("duplicate instance name")
		}
		seen[k.Value] = true
	}
	return nil
}

// convertSQLInstances applies only reviewed L11 field mappings, never GORM.
func convertSQLInstances(instances *yaml.Node, report io.Writer) (bool, error) {
	if instances == nil {
		return false, nil
	}
	changed := false
	for i := 1; i < len(instances.Content); i += 2 {
		cfg := instances.Content[i]
		if cfg.Kind != yaml.MappingNode {
			return false, errors.New("SQL instance requires a configuration map")
		}
		for _, key := range []string{"dsn", "enable_logging", "with_resilience", "resilience"} {
			if mapValue(cfg, key) != nil {
				return false, fmt.Errorf("SQL field %s requires explicit manual migration; values omitted", key)
			}
		}
		pool := mapValue(cfg, "pool")
		hasPool := pool != nil
		if pool == nil {
			pool = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		}
		var content []*yaml.Node
		for j := 0; j < len(cfg.Content); j += 2 {
			key, value := cfg.Content[j], cfg.Content[j+1]
			if renamed, ok := fieldMappings["sql"][key.Value]; ok {
				if value.Kind != yaml.ScalarNode {
					return false, errors.New("SQL pool field requires an explicit scalar; value omitted")
				}
				if key.Value == "max_open_connections" || key.Value == "max_idle_connections" {
					var n int64
					if err := value.Decode(&n); err != nil || n <= 0 {
						return false, errors.New("SQL legacy zero or negative pool limit requires a manual default decision; value omitted")
					}
				} else {
					if value.Tag != "!!str" {
						return false, errors.New("SQL duration requires explicit units; value omitted")
					}
					duration, err := time.ParseDuration(value.Value)
					if err != nil || duration < 0 || (duration == 0 && key.Value != "conn_max_idle_time") {
						return false, errors.New("SQL legacy duration requires a manual default decision; value omitted")
					}
				}

				if hasPool {
					return false, errors.New("SQL pool fields collide with explicit pool configuration")
				}
				key.Value = renamed
				pool.Content = append(pool.Content, key, value)
				changed = true
				continue
			}
			if key.Value == "driver" {
				if mapValue(cfg, "backend") != nil {
					return false, errors.New("SQL driver and backend collide")
				}
				backend := ""
				switch value.Value {
				case "pgx", "postgres":
					backend = "postgres"
				case "mysql":
					backend = "mysql"
				case "mariadb":
					backend = "mysql"
				case "sqlite", "sqlite3":
					backend = "sqlite"
				default:
					return false, errors.New("SQL driver requires explicit manual migration; value omitted")
				}
				if value.Value == "mariadb" {
					if mapValue(cfg, "flavor") != nil {
						return false, errors.New("SQL flavor collision")
					}
					content = append(content, scalar("flavor"), scalar("mariadb"))
				}
				key.Value = "backend"
				value.Value = backend
				changed = true
			}
			content = append(content, key, value)
		}
		if !hasPool && len(pool.Content) > 0 {
			content = append(content, scalar("pool"), pool)
		}
		cfg.Content = content
	}
	if changed {
		_, _ = fmt.Fprintln(report, "converted SQL fields; operation_timeout no longer wraps native queries")
	}
	return changed, nil
}
