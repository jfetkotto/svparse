package parser

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// After "var" the data type may be left out (LRM 6.8), so a lone name is what
// is declared and a name followed by another is its type.
func TestVarWithImplicitType(t *testing.T) {
	f, errs := parseDecls(t, `module m;
  var a;
  var b = 1'b0;
  var c [2];
  var d, e;
  var my_t f;
  var pkg::t g;
  var my_t [1:0] h;
  var static i;
  initial begin var j; var k = 1'b1; end
endmodule
class c; var l; endclass`)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	types := map[string]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok {
			types[v.Name] = v.Type.Name
		}
		return true
	})
	want := map[string]string{"a": "", "b": "", "c": "", "d": "", "e": "", "f": "my_t", "g": "t", "h": "my_t", "i": "", "j": "", "k": "", "l": ""}
	for name, typ := range want {
		if got, ok := types[name]; !ok || got != typ {
			t.Errorf("%s: declared %v, type %q, want %q", name, ok, got, typ)
		}
	}
}
