// Package guard keeps float arithmetic out of the money code (decimal-migration requirement 4.3).
//
// It parses every non-test Go file under the financial packages and fails on any float64 or
// float32 identifier, or strconv.ParseFloat / strconv.FormatFloat call, inside a function that is
// not listed in allowlist.txt. It also fails when an allowlist entry no longer matches anything,
// so the list only shrinks. Every file outside pkg/util/decimal that imports shopspring/decimal
// directly is also a failure.
//
// Print the current uses with: go test ./internal/pkg/core-engine/guard/ -run TestFloatGuard -v -list-uses
package guard

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

var listUses = flag.Bool("list-uses", false, "print every float use found, in allowlist format")

// financial lists the directories (relative to internal/pkg/core-engine) that hold money code.
var financial = []string{"domain", "usecase", "repository"}

func coreEngineDir(t *testing.T) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

func moduleRoot(t *testing.T) string {
	return filepath.Clean(filepath.Join(coreEngineDir(t), "..", "..", ".."))
}

// floatUses returns "relative/file.go|Function" for every float use, with its count.
func floatUses(t *testing.T) map[string]int {
	t.Helper()
	root := coreEngineDir(t)
	uses := map[string]int{}
	for _, dir := range financial {
		err := filepath.Walk(filepath.Join(root, dir), func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				if info.Name() == "mocks" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			for _, decl := range f.Decls {
				name := declName(decl)
				ast.Inspect(decl, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.Ident:
						if x.Name == "float64" || x.Name == "float32" {
							uses[rel+"|"+name]++
						}
					case *ast.SelectorExpr:
						if pkg, ok := x.X.(*ast.Ident); ok && pkg.Name == "strconv" && (x.Sel.Name == "ParseFloat" || x.Sel.Name == "FormatFloat") {
							uses[rel+"|"+name]++
						}
						if pkg, ok := x.X.(*ast.Ident); ok && pkg.Name == "decimal" && (x.Sel.Name == "ParseDecimal" || x.Sel.Name == "FormatDecimal") {
							uses[rel+"|"+name]++
						}
					}
					return true
				})
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return uses
}

func declName(d ast.Decl) string {
	switch x := d.(type) {
	case *ast.FuncDecl:
		if x.Recv != nil && len(x.Recv.List) > 0 {
			return recvName(x.Recv.List[0].Type) + "." + x.Name.Name
		}
		return x.Name.Name
	case *ast.GenDecl:
		for _, s := range x.Specs {
			switch sp := s.(type) {
			case *ast.TypeSpec:
				return "type " + sp.Name.Name
			case *ast.ValueSpec:
				if len(sp.Names) > 0 {
					return "var " + sp.Names[0].Name
				}
			}
		}
	}
	return "?"
}

func recvName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.StarExpr:
		return recvName(x.X)
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		return recvName(x.X)
	}
	return "?"
}

func readAllowlist(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join(coreEngineDir(t), "guard", "allowlist.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 || strings.TrimSpace(parts[2]) == "" {
			t.Fatalf("allowlist line needs file|function|reason: %q", line)
		}
		out[parts[0]+"|"+parts[1]] = parts[2]
	}
	return out
}

func TestFloatGuard(t *testing.T) {
	uses := floatUses(t)
	if *listUses {
		var keys []string
		for k := range uses {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s|%d uses\n", k, uses[k])
		}
	}
	allowed := readAllowlist(t)
	var violations, stale []string
	for k, n := range uses {
		if _, ok := allowed[k]; !ok {
			violations = append(violations, fmt.Sprintf("%s (%d)", k, n))
		}
	}
	for k := range allowed {
		if _, ok := uses[k]; !ok {
			stale = append(stale, k)
		}
	}
	sort.Strings(violations)
	sort.Strings(stale)
	if len(violations) > 0 {
		t.Errorf("float used for money outside the allowlist; use pkg/util/decimal:\n  %s", strings.Join(violations, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("allowlist entries that no longer use floats; remove them:\n  %s", strings.Join(stale, "\n  "))
	}
}

func TestOnlyTheWrapperImportsShopspring(t *testing.T) {
	root := moduleRoot(t)
	wrapper := filepath.Join(root, "pkg", "util", "decimal")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == "vendor" || strings.HasPrefix(info.Name(), ".")) {
			return filepath.SkipDir
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasPrefix(path, wrapper) {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			if strings.Contains(imp.Path.Value, "shopspring/decimal") {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s imports shopspring/decimal; use pkg/util/decimal", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
