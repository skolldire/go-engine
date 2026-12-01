package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var evidenceLink = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)

// guides checks evidence rather than inferring migration from a destination name.
func guides(matrix string) error {
	f, err := os.DirFS(filepath.Dir(matrix)).Open(filepath.Base(matrix))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1<<24)
	var problems []string
	checked := 0
	for scanner.Scan() {
		line := scanner.Text()
		match := rowPattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 6 {
			continue
		}
		status := strings.TrimSpace(cells[4])
		if status != "MIGRADO" && status != "MIGRADO CON RUPTURA" {
			continue
		}
		checked++
		valid := false
		for _, link := range evidenceLink.FindAllStringSubmatch(cells[5], -1) {
			target := strings.SplitN(link[2], "#", 2)[0]
			if target == "" {
				target = filepath.Base(matrix)
			}
			if strings.Contains(target, " 2") {
				continue
			}
			path := filepath.Join(filepath.Dir(matrix), filepath.FromSlash(target))
			data, e := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
			if e != nil {
				continue
			}
			if status == "MIGRADO" {
				valid = strings.HasSuffix(path, "_test.go") && linkedTestExists(data, link[1])
			} else {
				valid = strings.Contains(string(data), match[1])
			}
			if valid {
				break
			}
		}
		if !valid {
			problems = append(problems, match[1]+": missing "+map[bool]string{true: "guide naming the full identifier", false: "existing linked test"}[status == "MIGRADO CON RUPTURA"])
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("guide evidence: %d failures\n%s", len(problems), strings.Join(problems, "\n"))
	}
	fmt.Printf("guide evidence: %d rows pass\n", checked)
	return nil
}

func linkedTestExists(data []byte, name string) bool {
	if !strings.HasPrefix(name, "Test") {
		return false
	}
	file, err := parser.ParseFile(token.NewFileSet(), "evidence_test.go", data, parser.SkipObjectResolution)
	if err != nil {
		return false
	}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
			return true
		}
	}
	return false
}
