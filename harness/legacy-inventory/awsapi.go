package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// awsAPI checks the compiler's exported types, including inferred variable
// types, aliases, named function types and generic arguments.
func awsAPI(root string) error {
	data, err := fs.ReadFile(os.DirFS(root), "modules.tsv")
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) < 4 || !strings.HasPrefix(fields[0], "aws/") || fields[3] == "coordinated" {
			continue
		}
		if err := awsModuleAPI(filepath.Join(root, fields[0])); err != nil {
			return err
		}
	}
	return nil
}

func awsModuleAPI(dir string) error {
	cmd := exec.Command("go", "list", "-deps", "-export", "-json", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("%s: %w: %s", dir, err, exit.Stderr)
		}
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(out))
	files := make(map[string]string)
	var own []string
	for {
		var item struct {
			ImportPath string
			Export     string
			DepOnly    bool
		}
		if err := decoder.Decode(&item); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
		files[item.ImportPath] = item.Export
		if !item.DepOnly {
			own = append(own, item.ImportPath)
		}
	}
	reader := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(files[path])
	})
	for _, path := range own {
		pkg, err := reader.Import(path)
		if err != nil {
			return err
		}
		scope := pkg.Scope()
		for _, name := range scope.Names() {
			object := scope.Lookup(name)
			if !object.Exported() {
				continue
			}
			if sdk := sdkType(object.Type(), make(map[types.Type]bool)); sdk != "" {
				return fmt.Errorf("%s.%s exposes SDK package %s", path, name, sdk)
			}
		}
	}
	return nil
}

func sdkType(t types.Type, seen map[types.Type]bool) string {
	if t == nil || seen[t] {
		return ""
	}
	seen[t] = true
	check := func(t types.Type) string { return sdkType(t, seen) }
	prohibited := func(pkg *types.Package) string {
		if pkg != nil && strings.HasPrefix(pkg.Path(), "github.com/aws/aws-sdk-go-v2") {
			return pkg.Path()
		}
		return ""
	}
	switch t := t.(type) {
	case *types.Alias:
		if path := prohibited(t.Obj().Pkg()); path != "" {
			return path
		}
		return check(types.Unalias(t))
	case *types.Named:
		if path := prohibited(t.Obj().Pkg()); path != "" {
			return path
		}
		for arg := range t.TypeArgs().Types() {
			if path := check(arg); path != "" {
				return path
			}
		}
		for method := range t.Methods() {
			if method.Exported() && !isAWSEscapeHatch(method) {
				if path := check(method.Type()); path != "" {
					return path
				}
			}
		}
		return check(t.Underlying())
	case *types.Signature:
		for params := range t.TypeParams().TypeParams() {
			if path := check(params.Constraint()); path != "" {
				return path
			}
		}
		if path := check(t.Params()); path != "" {
			return path
		}
		return check(t.Results())
	case *types.Tuple:
		for v := range t.Variables() {
			if path := check(v.Type()); path != "" {
				return path
			}
		}
	case *types.Struct:
		for field := range t.Fields() {
			if field.Exported() || field.Embedded() {
				if path := check(field.Type()); path != "" {
					return path
				}
			}
		}
	case *types.Interface:
		for method := range t.Methods() {
			if method.Exported() {
				if path := check(method.Type()); path != "" {
					return path
				}
			}
		}
		for embedded := range t.EmbeddedTypes() {
			if path := check(embedded); path != "" {
				return path
			}
		}
	case *types.Union:
		for term := range t.Terms() {
			if path := check(term.Type()); path != "" {
				return path
			}
		}
	case *types.Map:
		if path := check(t.Key()); path != "" {
			return path
		}
		return check(t.Elem())
	case interface{ Elem() types.Type }:
		return check(t.Elem())
	}
	return ""
}

func isAWSEscapeHatch(method *types.Func) bool {
	return method.Name() == "Raw" && method.Pkg() != nil &&
		strings.HasPrefix(method.Pkg().Path(), "github.com/skolldire/go-engine/aws/")
}
