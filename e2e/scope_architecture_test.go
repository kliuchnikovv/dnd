package e2e

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The scope package is a filter over the registry, and that is all it may be.
//
// It must not hold a registry of its own: a second table of permissions
// would lag behind the first, and the whole point of the registry is that it
// is the single truth. It must not decide: a filter that both decides and
// filters is a filter whose behaviour nobody can predict.
//
// The direction is fixed too: the scope package knows the llm package and
// nothing else. If it knew the domain, it could filter by something the
// registry does not say, and the registry would stop being the truth.
func TestTheScopePackageHasNoRegistryOfItsOwn(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "../scope/scope.go", nil, 0)
	if err != nil {
		t.Fatalf("parsing the scope package: %v", err)
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				if name.Name == "Capabilities" || strings.HasSuffix(name.Name, "Scopes") {
					t.Errorf("the scope package declares %q: a second table of "+
						"permissions would lag behind the registry", name.Name)
				}
			}
		}
	}
}

// The scope package must not depend on the domain: it filters what the
// registry says, and nothing else. A dependency on core or store would let it
// filter by something the registry does not name, and the registry would stop
// being the single truth about permissions.
func TestTheScopePackageDoesNotDependOnTheDomain(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "../scope/scope.go", nil, 0)
	if err != nil {
		t.Fatalf("parsing the scope package: %v", err)
	}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		for _, forbidden := range []string{
			"github.com/kliuchnikovv/dnd/core",
			"github.com/kliuchnikovv/dnd/store",
			"github.com/kliuchnikovv/dnd/rules",
		} {
			if path == forbidden {
				t.Errorf("the scope package imports %q: it filters by the "+
					"registry and by nothing else", path)
			}
		}
	}
}

// The filter is the only way to the material. A role's prompt is built from
// what the filter returned, and the packages that assemble prompts must call
// the filter rather than assemble the material themselves.
//
// The test reads the source of the prompt builders and looks for the filter
// call. It is a source check rather than a behavioural one, and that is
// deliberate: a behavioural check would prove that the scope is in force
// today, while this proves that the only path to the material is the one
// that consults the registry.
func TestPromptBuildersGoThroughTheFilter(t *testing.T) {
	builders := map[string]string{
		"../actor/actor.go":   "scope.Select",
		"../master/master.go": "scope.Select",
	}
	for path, call := range builders {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		if !strings.Contains(string(body), call) {
			t.Errorf("%s assembles its material without %q: the filter is "+
				"the only path to the prompt", path, call)
		}
	}
}

// The filter must be used where the material is built, not merely mentioned:
// a call in a comment would satisfy the previous test. This one parses the
// source and looks for the call expression.
func TestTheFilterIsActuallyCalled(t *testing.T) {
	for _, path := range []string{"../actor/actor.go", "../master/master.go"} {
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", path, err)
		}
		found := false
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if ok && pkg.Name == "scope" && sel.Sel.Name == "Select" {
				found = true
			}
			return true
		})
		if !found {
			t.Errorf("%s does not call scope.Select: the registry is not consulted", path)
		}
	}
}

// The scope package must not become a way to write state. It filters text,
// and that is all.
func TestTheScopePackageWritesNothing(t *testing.T) {
	err := filepath.Walk("../scope", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if perr != nil {
			return perr
		}
		ast.Inspect(f, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for _, lhs := range assign.Lhs {
				index, ok := lhs.(*ast.IndexExpr)
				if !ok {
					continue
				}
				sel, ok := index.X.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				t.Errorf("%s writes to %s.%s: the scope package filters text and "+
					"writes nothing", path, sel.X, sel.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking the scope package: %v", err)
	}
}
