package sema

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// claimFree are the exported Model methods that only read what Compilation.Model
// built, taking no claim, so a binder may call them while holding one.
var claimFree = map[string]bool{"ScopeOf": true, "DefinitionScope": true}

// The model's claim is not reentrant: a binder that holds it and asks the Model
// again (an exported method, or a binder made with newBinder) waits for itself
// forever. Binder and interpreter code may only make sub-binders that copy
// building, which is how the claim is shared (see claim). This reads their
// source, so the mistake is found without the input that reaches it.
func TestBinderNeverReentersTheClaim(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil || !underClaim(fn.Recv.List[0].Type) {
				continue
			}
			checked++
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					sel, ok := n.Fun.(*ast.SelectorExpr)
					if !ok {
						break
					}
					switch {
					case sel.Sel.Name == "newBinder":
						t.Errorf("%s: %s makes a binder with newBinder, which does not share the claim", fset.Position(n.Pos()), fn.Name.Name)
					case ast.IsExported(sel.Sel.Name) && isModel(sel.X) && !claimFree[sel.Sel.Name]:
						t.Errorf("%s: %s calls Model.%s, which may claim again", fset.Position(n.Pos()), fn.Name.Name, sel.Sel.Name)
					}
				case *ast.CompositeLit:
					if id, ok := n.Type.(*ast.Ident); ok && id.Name == "binder" && !hasKey(n, "building") {
						t.Errorf("%s: %s makes a binder that does not copy building", fset.Position(n.Pos()), fn.Name.Name)
					}
				}
				return true
			})
		}
	}
	if checked < 100 {
		t.Fatalf("only %d binder methods found; has the receiver changed?", checked)
	}
}

// underClaim is whether a method of this receiver type may run while the
// claim is held: the binder's, and the constant function interpreter's.
func underClaim(recv ast.Expr) bool {
	star, ok := recv.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := star.X.(*ast.Ident)
	return ok && (id.Name == "binder" || id.Name == "interp")
}

// isModel is whether x names the Model: b.m, it.b.m, or a local m.
func isModel(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.SelectorExpr:
		return x.Sel.Name == "m"
	case *ast.Ident:
		return x.Name == "m"
	}
	return false
}

func hasKey(lit *ast.CompositeLit, key string) bool {
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == key {
				return true
			}
		}
	}
	return false
}
