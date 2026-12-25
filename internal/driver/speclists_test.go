package driver

import (
	"slices"
	"strings"
	"testing"
)

// A parameter list that makes no specialization of its class is reported where
// it is written, once and whatever is taken from the class, and nothing is said
// of what has no value or type because of it (LRM 8.25, 23.10).
func TestParameterListsOfClasses(t *testing.T) {
	const classes = `package pk; class C #(int p = 1); localparam int q = p; localparam int k = 5; typedef logic [p:0] t; typedef enum {A, B} e; static int s; static function int f(); return p; endfunction endclass
class D #(int p); localparam int q = p; localparam int k = 5; typedef logic [p:0] t; typedef enum {A, B} e; static int s; static function int f(); return p; endfunction endclass
class T #(type t = int); localparam int q = $bits(t); localparam int k = 5; typedef enum {A, B} e; static int s; static function int f(); return q; endfunction endclass endpackage
`
	lists := []struct{ list, want string }{
		{"C#(1, 2)", `class "C" has 1 parameters, not 2 (8.25)`},
		{"pk::C#(1, 2)", `class "C" has 1 parameters, not 2 (8.25)`},
		{"D#()", `parameter "p" of class "D" has no default and is not given a value (8.25)`},
		{"D#(.p())", `parameter "p" of class "D" has no default and is not given a value (8.25)`},
		{"C#(.p(1), .p(2))", `parameter "p" of class "C" is given a value more than once (23.10.2.2)`},
		{"C#(.zz(1))", `class "C" has no parameter "zz" (23.10.2.2)`},
		{"C#(.q(1))", `parameter "q" of class "C" is local and cannot be given a value (6.20.4)`},
		{"C#(int)", `parameter "p" of class "C" takes a value, not a type (6.20.2)`},
		{"T#(5)", `type parameter "t" of class "T" takes a type, not a value (6.20.3)`},
		{"C#(undefd)", `"undefd" is not declared (23.9)`},
		{"C#(v)", `"v" is not a constant (11.2.1)`},
		{"C#($time)", `$time is not a constant function (11.2.1)`},
	}
	for _, l := range lists {
		for _, use := range []string{
			"localparam int a = %::q;", "localparam int a = %::k;", "localparam int a = %::A;",
			"int i; initial i = %::q;", "int i; initial i = %::k + 1;", "int i; initial i = %::B;",
			"int i; initial i = %::s;", "int i; initial i = %::f();", "initial %::s = 1;",
			"int i = %::q;", "wire [31:0] w = %::q;", "logic [%::k:0] w;",
			"%::e x;", "typedef %::e x; x y;", "% c;", "% c = new;", "typedef % c; c d;",
			"class E extends %; endclass", "sub #(%::q) u();", "psub u(.x(%::q));",
			"if (%::k == 5) begin : g int z; end", "pk::C#(%::q) c;", "pk::T#(%) c;", "pk::T#(%::e) c;",
			"localparam int a = pk::C#(%::q)::q;", "function %::e g(); return %::A; endfunction",
		} {
			src := classes + "module sub #(int p = 1); endmodule module psub(input int x); endmodule\nmodule m; import pk::*; int v;\n" + strings.ReplaceAll(use, "%", l.list) + "\nendmodule\n"
			for _, queryFirst := range []bool{false, true} {
				_, got := throughMessages(t, queryFirst, src)
				for i, s := range got {
					if got[i] = strings.TrimPrefix(s, "6: "); got[i] == s {
						t.Errorf("%s of %s: said elsewhere: %s", use, l.list, s)
					}
				}
				// The passes may both find it, which the driver reports once.
				slices.Sort(got)
				got = slices.Compact(got)
				if !slices.Equal(got, []string{l.want}) {
					t.Errorf("queries first %v, %s of %s:\ngot  %q\nwant %q", queryFirst, use, l.list, got, l.want)
				}
			}
		}
	}
}

// The lists that are right, and the bare names that stand for a specialization
// where they are written (LRM 8.25.1).
func TestParameterListsThatAreRight(t *testing.T) {
	for _, src := range []string{
		`class D #(int p); typedef logic [p:0] t; localparam int q = p; static function t f(D x); return D::q; endfunction D n; endclass
module m; D#(3) d; int i; initial i = D#(4)::f(null); endmodule`,
		`class D #(int p); typedef logic [p:0] t; extern static function t f(); endclass
function D::t D::f(); return p; endfunction module m; int i; initial i = D#(4)::f(); endmodule`,
		`class D #(int p); localparam int q = p; endclass class E extends D#(2); localparam int r = D::q; endclass module m; E e; endmodule`,
		`class C #(int p = 1, int r = p); localparam int q = p + r; endclass module m; localparam int a = C#(.p())::q + C#(.r(2), .p(1))::q + C#()::q; endmodule`,
		`module m; for (genvar g = 0; g < 2; g++) begin : b class C #(int p = 1); localparam int q = p; endclass int i = C#(g)::q; end endmodule`,
		`class C #(int p = 1); localparam int q = p; endclass module m #(int W = 2); const int v = 3; localparam int a = C#($bits(v) + W)::q; function int f(int x); return x; endfunction int i = C#(f(W))::q; endmodule`,
	} {
		if _, got := throughMessages(t, false, src); len(got) > 0 {
			t.Errorf("%s\ngot %q", src, got)
		}
	}
}

// What is wrong inside the value or type given to a parameter is reported
// though the class it is given to then has no specialization (LRM 8.25).
func TestFindingsInParameterValues(t *testing.T) {
	const classes = "class D #(int i = 1); localparam string s = \"a\"; localparam int V = i; endclass\nclass T #(type t = int); localparam int W = $bits(t); endclass\n"
	for _, value := range []string{"D#(D#(j)::s + 1)::V", "T#(logic [D#(j)::s + 1:0])::W", "T#(D#(D#(j)::s + 1))::W"} {
		_, got := throughMessages(t, false, classes+"class X #(int j = 1); localparam int L =\n"+value+";\nendclass module m; localparam int z = X#(2)::L; endmodule\n")
		if !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "4: ") && strings.Contains(s, "does not apply") }) {
			t.Errorf("%s\ngot %q, want the operator reported", value, got)
		}
	}
}

// A property or method of each object is not reached through the class, whatever
// specialization is named (LRM 8.5, 8.6).
func TestObjectMembersOfSpecializationsAreNoConstants(t *testing.T) {
	for expr, want := range map[string]string{
		"C#(2)::v":   `4: property "v" needs an object (8.5)`,
		"C#(2)::g()": `4: method "g" needs an object (8.6)`,
	} {
		_, got := throughMessages(t, false, "class C #(int p = 1); int v; function int g(); return p; endfunction endclass\nmodule m;\nlocalparam int a =\n"+expr+";\nendmodule\n")
		if !slices.Equal(got, []string{want}) {
			t.Errorf("%s: got %q, want %q", expr, got, want)
		}
	}
}

// Two instances of a module each have a class of their own (LRM 8.25), which
// print alike.
func TestClassesOfTwoInstancesAreToldApart(t *testing.T) {
	_, got := throughMessages(t, false, `module s #(int w = 1); class C #(int i = 1); logic [w:0] v; endclass C#(1) c; endmodule
module m; s #(2) a(); s #(3) b(); initial a.c = b.c; endmodule`)
	want := "2: cannot assign C#(i=32'sh00000001) to C#(i=32'sh00000001): the w around it is 32'sh00000003, not 32'sh00000002 (8.14)"
	if !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, want)
	}
}
