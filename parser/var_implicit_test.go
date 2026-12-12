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
  var signed m;
  var unsigned n = 1'b0;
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
	want := map[string]string{"a": "", "b": "", "c": "", "d": "", "e": "", "f": "my_t", "g": "t", "h": "my_t", "i": "", "j": "", "k": "", "l": "", "m": "", "n": ""}
	for name, typ := range want {
		if got, ok := types[name]; !ok || got != typ {
			t.Errorf("%s: declared %v, type %q, want %q", name, ok, got, typ)
		}
	}
}

// The lifetime comes after "var" (LRM A.2.1.3), with the type or without it.
func TestVarWithLifetime(t *testing.T) {
	f, errs := parseDecls(t, `module m;
  var static a;
  initial begin
    var automatic b = 0;
    var automatic int c = 0;
    const var automatic d = 0;
    const automatic int e = 0;
    automatic var g = 0;
  end
  function automatic int h(); var automatic logic i = 0; return i; endfunction
endmodule`)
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
	want := map[string]string{"a": "", "b": "", "c": "int", "d": "", "e": "int", "g": "", "i": "logic"}
	for name, typ := range want {
		if got, ok := types[name]; !ok || got != typ {
			t.Errorf("%s: declared %v, type %q, want %q", name, ok, got, typ)
		}
	}
}
