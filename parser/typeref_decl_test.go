package parser

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// "type(expr)" is a data type (LRM 6.23, A.2.2.1), so it begins a declaration
// at module scope, in a block and in a for loop's initialiser.
func TestTypeReferenceDeclarations(t *testing.T) {
	f, errs := parseDecls(t, `module m;
  type(P) a;
  type(P) b = P, c;
  type(x + y) d;
  initial begin
    type(P) e = P;
    for (type(n) f = 0, type(n) g = 1; f < n; f++) ;
    for (int h = 0, type(n) i = 1; h < n; h++) ;
  end
  if (type(a) == type(b)) begin end
endmodule`)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok && v.Type.TypeRef != nil {
			got[v.Name] = true
		}
		return true
	})
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "i"} {
		if !got[name] {
			t.Errorf("%s is not declared by a type reference", name)
		}
	}
}
