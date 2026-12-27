package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// outerKinds are the names of an outer module whose value rests on its
// parameters, each with the expression that gives the N of the outer instance
// when a nested module reads it (LRM 23.4). Every parameter is overridden
// alike, so that N is 2 in one instance and 3 in the other and 1 by default.
var outerKinds = []struct{ name, expr string }{
	{"parameter", "N"},
	{"untyped parameter", "$bits(U)"},
	{"localparam", "L / 10"},
	{"type parameter", "$bits(T)"},
	{"typedef", "$bits(vec)"},
	{"typedef of a type parameter", "$bits(pair) / 2"},
	{"function", "f(0)"},
	{"function with a type of the outer", "g(8'hff)"},
	{"enum member", "EA"},
	{"enum type", "$bits(sized)"},
	{"array parameter", "A[1]"},
	{"struct parameter", "S.x"},
	{"string parameter", "STR.len()"},
	{"real parameter", "int'(R * 2.0)"},
	{"net", "$bits(w)"},
	{"variable", "$bits(v)"},
	{"port", "$bits(p)"},
	{"class", "box#(int)::K"},
	{"class with a value of the outer", "gen#(N)::K"},
}

// outerSource is a design of two instances of a module with N = 2 and N = 3,
// set as way says, and a nested module that reads expr in every place a
// constant can be. The nested module says what it got in each: "place=value".
func outerSource(expr, way string) string {
	inst := func(name string, n int) string {
		a := fmt.Sprintf("'{0, %d}", n)
		values := []struct{ name, value string }{
			{"N", fmt.Sprint(n)}, {"T", fmt.Sprintf("logic [%d:0]", n-1)}, {"U", fmt.Sprintf("%d'd1", n)}, {"A", a}, {"S", fmt.Sprintf("'{x: %d, y: 0}", n)},
			{"STR", `"` + strings.Repeat("s", n) + `"`}, {"R", fmt.Sprintf("%d.0 / 2.0", n)},
		}
		var ovs, defs []string
		for _, v := range values {
			switch {
			case way == "name" || way == "defparam" && v.name == "T": // a defparam gives no type
				ovs = append(ovs, "."+v.name+"("+v.value+")")
			case way == "position":
				ovs = append(ovs, v.value)
			default:
				defs = append(defs, "defparam "+name+"."+v.name+" = "+v.value+";")
			}
		}
		return "  o #(" + strings.Join(ovs, ", ") + ") " + name + "(.p());\n  " + strings.Join(defs, " ") + "\n"
	}
	var b strings.Builder
	b.WriteString(`package pk; typedef struct packed {int x; int y;} st; typedef int arr [2]; endpackage
module o import pk::*; #(parameter int N = 1, parameter type T = logic [0:0], parameter U = 1'b1, parameter arr A = '{0, 1}, parameter st S = '{x: 1, y: 0},
    parameter string STR = "s", parameter real R = 0.5) (input logic [N-1:0] p);
  localparam int L = N * 10;
  typedef logic [N-1:0] vec;
  typedef struct packed {T a; T b;} pair;
  typedef enum {EA = N, EB} en;
  typedef enum logic [N-1:0] {SA} sized;
  function automatic int f(int x); return x + N; endfunction
  function automatic int g(vec x); g = 0; foreach (x[i]) g += x[i]; endfunction
  class box #(type Q = int); localparam int K = N; endclass
  class gen #(int M = 1); localparam int K = M; endclass
  wire [N-1:0] w;
  vec v;
  module leaf #(int X = 1); ` + says("X", "override") + ` endmodule
`)
	fmt.Fprintf(&b, `  module i #(int P = %[1]s, parameter type Q = logic [%[1]s-1:0]) (input logic [%[1]s-1:0] ip);
    localparam int K = %[1]s;
    localparam logic [%[1]s-1:0] D = '1;
    wire [%[1]s-1:0] iw;
    logic iv [%[1]s];
    typedef struct packed {logic [%[1]s-1:0] m;} it;
    enum {IA = %[1]s - 1, IB} ie;
    function automatic int fn(int x); int s; s = 0; for (int k = 0; k < %[1]s; k++) s += x; return s; endfunction
    class ic; localparam int CK = %[1]s; endclass
`, expr)
	for _, p := range [][2]string{
		{"K", "localparam"}, {"P", "default"}, {"$bits(Q)", "typedefault"}, {"$bits(D)", "paramrange"}, {"$bits(ip)", "port"}, {"$bits(iw)", "net"},
		{"$size(iv)", "unpacked"}, {"$bits(it)", "struct"}, {"IB", "enum"}, {"fn(1)", "function"}, {"ic::CK", "class"}, {expr, "condition"},
	} {
		b.WriteString("    " + says(p[0], p[1]) + "\n")
	}
	fmt.Fprintf(&b, `    case (%[1]s) 1: $error("case=1"); 2: $error("case=2"); 3: $error("case=3"); default: $error("case=x"); endcase
    for (genvar q = 0; q < %[1]s; q++) begin : lp if (q == %[1]s - 1) begin %[2]s end end
    leaf #(%[1]s) lf();
    module deep; localparam int DK = %[1]s; %[3]s endmodule
    deep dp();
    if (1) begin : blk localparam int BK = %[1]s; %[4]s end
  endmodule
  i u(.ip());
endmodule
module top;
`, expr, says("q + 1", "loop"), says("DK", "deep"), says("BK", "block"))
	b.WriteString(inst("a", 2) + inst("b", 3))
	if way == "default" {
		return strings.Replace(b.String(), inst("a", 2)+inst("b", 3), "  o a(.p());\n", 1) + "endmodule\n"
	}
	return b.String() + "endmodule\n"
}

// says is an elaboration task that names place and the value of expr.
func says(expr, place string) string {
	return fmt.Sprintf(`if ((%[1]s) == 1) $error("%[2]s=1"); else if ((%[1]s) == 2) $error("%[2]s=2"); else if ((%[1]s) == 3) $error("%[2]s=3"); else $error("%[2]s=x");`, expr, place)
}

// said is what the elaboration tasks of a design said, sorted, and any other
// error.
func said(ds []diag.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		if d.Severity == diag.Error {
			out = append(out, strings.TrimPrefix(d.Message, "$error: "))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// differ is what is in only one of two lists.
func differ(got, want []string) string {
	only := func(a, b []string) []string {
		return slices.DeleteFunc(slices.Clone(a), func(s string) bool { return slices.Contains(b, s) })
	}
	return fmt.Sprintf("missing %q, not wanted %q", only(want, got), only(got, want))
}

var outerPlaces = []string{"block", "case", "class", "condition", "deep", "default", "enum", "function", "localparam", "loop", "net", "override", "paramrange", "port", "struct", "typedefault", "unpacked"}

// A name of the outer module that a nested one uses means that of the outer
// instance it is in (LRM 23.4, 23.10), whatever the name is, wherever it is used
// and however the value was set.
func TestNestedModuleReadsTheOuterInstance(t *testing.T) {
	for _, k := range outerKinds {
		for _, way := range []string{"default", "name", "position", "defparam"} {
			t.Run(k.name+"/"+way, func(t *testing.T) {
				var want []string
				for _, p := range outerPlaces {
					if way == "default" {
						want = append(want, p+"=1")
					} else {
						want = append(want, p+"=2", p+"=3")
					}
				}
				slices.Sort(want)
				src := outerSource(k.expr, way)
				for _, opts := range []Options{{CheckAssignments: true}, {DisableSharing: true}} {
					_, ds := elaborate(t, src, opts)
					if got := said(ds); !slices.Equal(got, want) {
						t.Errorf("sharing off %v: %s", opts.DisableSharing, differ(got, want))
					}
				}
			})
		}
	}
}
