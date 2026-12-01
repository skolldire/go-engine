package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuidesEvidence(t *testing.T) {
	dir := t.TempDir()
	matrix := filepath.Join(dir, "parity.md")
	guide := filepath.Join(dir, "MIGRATION.md")
	test := filepath.Join(dir, "check_test.go")
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(guide, "pkg/old.Type.Method")
	write(test, "package example\nfunc TestEvidence(t *testing.T) {}")
	write(matrix, "| `pkg/old.Type.Method` | old | new | MIGRADO CON RUPTURA | [guide](MIGRATION.md#anchor) |\n| `pkg/old.Keep` | old | new | MIGRADO | [TestEvidence](check_test.go) |\n")
	if err := guides(matrix); err != nil {
		t.Fatal(err)
	}
	write(guide, "Type.Method")
	if err := guides(matrix); err == nil || !strings.Contains(err.Error(), "pkg/old.Type.Method") {
		t.Fatal(err)
	}
	write(test, "package example")
	if err := guides(matrix); err == nil || !strings.Contains(err.Error(), "pkg/old.Keep") {
		t.Fatal(err)
	}
	if err := os.Remove(test); err != nil {
		t.Fatal(err)
	}
	if err := guides(matrix); err == nil || !strings.Contains(err.Error(), "pkg/old.Keep") {
		t.Fatal(err)
	}
}
