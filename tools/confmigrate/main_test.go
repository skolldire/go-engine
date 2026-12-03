package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestSectionsAndIdempotence(t *testing.T) {
	for _, rule := range sectionMappings {
		t.Run(rule.old, func(t *testing.T) {
			value := "  option: retained\n"
			if rule.multiple && rule.old != "kafka" {
				value = "  cache:\n    option: retained\n"
			}
			input := []byte(rule.old + ":\n" + value)
			output, _, err := convert(input, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := yaml.Unmarshal(output, &got); err != nil {
				t.Fatal(err)
			}
			var target map[string]any
			var ok bool
			if rule.name == "aws" {
				aws, _ := got["aws"].(map[string]any)
				target, ok = aws["session"].(map[string]any)
			} else if service, found := awsServices[rule.name]; found {
				aws, _ := got["aws"].(map[string]any)
				target, ok = aws[service].(map[string]any)
			} else {
				target, ok = got[rule.name].(map[string]any)
			}
			if !ok {
				t.Fatal(string(output))
			}
			if rule.multiple {
				if _, ok := target["instances"]; !ok {
					t.Fatal(string(output))
				}
			}
			again, changed, e := convert(output, io.Discard)
			if e != nil || changed || !bytes.Equal(output, again) {
				t.Fatalf("not idempotent: %s %v", again, e)
			}
		})
	}
}
func TestGolden(t *testing.T) {
	entries, err := filepath.Glob("testdata/*.input.yaml")
	if err != nil || len(entries) == 0 {
		t.Fatal(err)
	}
	for _, path := range entries {
		t.Run(filepath.Base(path), func(t *testing.T) {
			input, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			want, e := os.ReadFile(strings.Replace(path, ".input.", ".output.", 1))
			if e != nil {
				t.Fatal(e)
			}
			got, _, e := convert(input, io.Discard)
			if e != nil || !bytes.Equal(got, want) {
				t.Fatalf("%s\n%v", got, e)
			}
		})
	}
}
func TestInvalidAndPreservation(t *testing.T) {
	for _, input := range []string{"redis_clients: [{cache: {}}, {cache: {}}]", "redis_clients: {Cache: {}}", "redis_clients: {bad.name: {}}", "redis_clients: 2", "redis_clients: {}\nredis: {}", "redis_clients: [{a: {}, b: {}}]", "router: {}\nrouter: {}", "[]", "router: {}\n---\nhealth: {}", "redis: {instances: {UPPER: {}}}"} {
		if _, _, err := convert([]byte(input), io.Discard); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
	input := []byte("# comment\nredis_clients:\n  cache: &settings {address: 'hidden'} # retained\nunknown: *settings\n")
	var report bytes.Buffer
	output, _, err := convert(input, &report)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"# comment", "&settings", "*settings", "'hidden'", "# retained"} {
		if !bytes.Contains(output, []byte(part)) {
			t.Fatalf("lost %s: %s", part, output)
		}
	}
	if strings.Contains(report.String(), "hidden") {
		t.Fatal("value leaked")
	}
}
func TestCLI(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.yaml")
	output := filepath.Join(dir, "output.yaml")
	if err := os.WriteFile(input, []byte("log: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, report bytes.Buffer
	for _, tc := range []struct {
		args []string
		code int
	}{{nil, 2}, {[]string{"-bad"}, 2}, {[]string{"-check", input}, 1}, {[]string{"-o", input, input}, 1}, {[]string{"-o", output, input}, 0}, {[]string{"-check", output}, 0}, {[]string{input}, 0}} {
		if got := run(tc.args, &out, &report); got != tc.code {
			t.Fatalf("%v: %d %s", tc.args, got, report.String())
		}
	}
	original, err := os.ReadFile(input)
	if err != nil || string(original) != "log: {}\n" {
		t.Fatal("input changed")
	}
}
func FuzzConversion(f *testing.F) {
	f.Add([]byte("redis_clients: [{cache: {host: localhost}}]\n"))
	f.Add([]byte("kafka: {brokers: [localhost]}\n"))
	f.Add([]byte("a: &a [*a]\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 16384 {
			return
		}
		output, _, err := convert(data, io.Discard)
		if err != nil {
			return
		}
		var node yaml.Node
		if err := yaml.Unmarshal(output, &node); err != nil {
			t.Fatal(err)
		}
		again, changed, err := convert(output, io.Discard)
		if err != nil || changed || !bytes.Equal(output, again) {
			t.Fatalf("not idempotent: %v", err)
		}
	})
}

func TestSQLFields(t *testing.T) {
	input := []byte("sqlc_clients:\n  main:\n    driver: mariadb\n    max_open_connections: 4\n    timeout: 30s\n")
	output, _, e := convert(input, io.Discard)
	if e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"backend: mysql", "flavor: mariadb", "max_open: 4", "operation_timeout: 30s"} {
		if !bytes.Contains(output, []byte(want)) {
			t.Fatal(string(output))
		}
	}
	again, changed, e := convert(output, io.Discard)
	if e != nil || changed || !bytes.Equal(output, again) {
		t.Fatal(e)
	}
	for _, bad := range []string{"sqlc_clients: {main: {dsn: secret}}", "sqlc_clients: {main: {driver: unknown}}", "sqlc_clients: {main: {pool: {}, timeout: 30s}}"} {
		if _, _, e := convert([]byte(bad), io.Discard); e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal(e)
		}
	}
}

func TestSQLZeroDefaultsRequireDecision(t *testing.T) {
	for _, input := range []string{"sqlc_clients: {main: {max_idle_connections: 0}}", "sqlc_clients: {main: {conn_max_lifetime: 0s}}", "sqlc_clients: {main: {timeout: 0}}"} {
		if _, _, err := convert([]byte(input), io.Discard); err == nil {
			t.Fatal("ambiguous legacy default silently converted")
		}
	}
}
