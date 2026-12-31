package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A parameter list that makes no specialization of its class is reported where
// it is written, once and whatever is taken from the class, and nothing is said
// of what has no value or type because of it (LRM 8.25, 23.10).
func TestParameterListsOfClasses(t *testing.T) {
	const packaged = `package pk; class C #(int p = 1); localparam int q = p; localparam int k = 5; typedef logic [p:0] t; typedef enum {A, B} e; static int s; static function int f(); return p; endfunction endclass
class D #(int p); localparam int q = p; localparam int k = 5; typedef logic [p:0] t; typedef enum {A, B} e; static int s; static function int f(); return p; endfunction endclass
class T #(type t = int); localparam int q = $bits(t); localparam int k = 5; typedef enum {A, B} e; static int s; static function int f(); return q; endfunction endclass endpackage
`
	lists := []struct{ list, want string }{
		{"C#(1, 2)", `class "C" has 1 parameters, not 2 (8.25)`},
		{"pk::C#(1, 2)", `class "C" has 1 parameters, not 2 (8.25)`},
		{"D#()", `parameter "p" of class "D" has no default and is not given a value (8.25)`},
		{"D#(.p())", `parameter "p" of class "D" has no default and is not given a value (8.25)`},
		{"C#(.p(1), .p(2))", `parameter "p" of class "C" is given a value more than once (23.10.2.2)`},
		{"C#(1, .p(2))", `the parameters of class "C" are given values both by order and by name (23.10.2)`},
		{"C#(.p(1), 2)", `the parameters of class "C" are given values both by order and by name (23.10.2)`},
		{"D#(1, .p())", `the parameters of class "D" are given values both by order and by name (23.10.2)`},
		{"C#(.zz(1))", `class "C" has no parameter "zz" (23.10.2.2)`},
		{"C#(.q(1))", `parameter "q" of class "C" is local and cannot be given a value (6.20.4)`},
		{"C#(int)", `parameter "p" of class "C" takes a value, not a type (6.20.2)`},
		{"T#(5)", `type parameter "t" of class "T" takes a type, not a value (6.20.3)`},
		{"C#(undefd)", `"undefd" is not declared (23.9)`},
		{"C#(v)", `"v" is not a constant (11.2.1)`},
		{"C#(type(v)'(v))", `"v" is not a constant (11.2.1)`},
		{"C#(st'{m: v})", `"v" is not a constant (11.2.1)`},
		{"C#(type(v)'($random))", `$random is not a constant function (11.2.1)`},
		{"C#($time)", `$time is not a constant function (11.2.1)`},
	}
	names := []string{"C", "D", "T"}
	for i, l := range lists {
		for j, use := range []string{
			"localparam int a = %::q;", "localparam int a = %::k;", "localparam int a = %::A;",
			"int i; initial i = %::q;", "int i; initial i = %::k + 1;", "int i; initial i = %::B;",
			"int i; initial i = %::s;", "int i; initial i = %::f();", "initial %::s = 1;",
			"int i = %::q;", "wire [31:0] w = %::q;", "logic [%::k:0] w;",
			"%::e x;", "typedef %::e x; x y;", "% c;", "% c = new;", "typedef % c; c d;",
			"class E extends %; endclass", "sub #(%::q) u();", "psub u(.x(%::q));",
			"if (%::k == 5) begin : g int z; end", "pk::C#(%::q) c;", "pk::T#(%) c;", "pk::T#(%::e) c;",
			"localparam int a = pk::C#(%::q)::q;", "function %::e g(); return %::A; endfunction",
		} {
			for k, prefix := range []string{"", "pk::", "$unit::", "$unit::"} {
				if prefix == "$unit::" && strings.Contains(use, "extends") || raceDetector && k > 0 && k != 1+(i+j)%3 {
					continue
				}
				classes, body, hide := packaged, strings.ReplaceAll(use, "%", l.list), ""
				if prefix != "" {
					body = qualify(body, prefix, names)
					hide = shadow(names, k == 3)
				}
				if prefix == "$unit::" {
					classes = strings.Replace(strings.TrimSuffix(packaged, " endpackage\n"), "package pk; ", "package pk; endpackage ", 1) + "\n"
					body = strings.ReplaceAll(body, "pk::", prefix)
				}
				src := classes + "module sub #(int p = 1); endmodule module psub(input int x); endmodule\nmodule m; import pk::*; " + hide + "int v; typedef struct packed { int m; } st;\n" + body + "\nendmodule\n"
				for _, queryFirst := range []bool{false, true} {
					if raceDetector && k > 0 && queryFirst != (j%2 == 0) {
						continue
					}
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
						t.Errorf("queries first %v, %s of %s, prefix %q:\ngot  %q\nwant %q", queryFirst, use, l.list, prefix, got, l.want)
					}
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

// Every kind of constant expression (LRM 11.2.1, 6.20.2) and of type can be
// given to a class, wherever a class is named, also where a variable has the
// name of what is meant: one in an outer scope, or one declared below (LRM
// 26.3). SVPARSE_DUMP names a directory to write the sources to, for another
// tool to read.
func TestLegalParameterLists(t *testing.T) {
	const packages = `package pk; localparam int PK = 2; int PV; typedef struct packed { logic [3:0] a; logic [3:0] b; } s_t; typedef enum int {EA = 1, EB = 2} e_t; typedef logic [2:0] lt; endpackage
interface bus #(parameter int BW = 4) (); logic [BW-1:0] d; endinterface
`
	const classes = `class C #(int p = 1, type T = int); typedef logic [7:0] t; static T q; localparam int V = p; static function int f(int a); return a + p; endfunction endclass
class T1 #(type T = int); T v; localparam int B = $bits(T); endclass
class T2 #(type T = int); T v; endclass
class S #(string s = "a"); localparam int V = s.len(); endclass
class H; static int m; endclass
`
	const module = `module m import pk::*; #(parameter int N = 3, parameter type Q = byte) (bus b);
  localparam int L = N + 1; localparam s_t K = '{a: 1, b: 2}; localparam int A [2] = '{1, 2}; localparam string str = "ab";
  int r; logic [7:0] w; int arr [5]; s_t v; H h; int dyn []; pk::e_t e; pk::s_t sa [2];
  function automatic int cf(int k); return k + 1; endfunction
  for (genvar g = 1; g < 3; g++) begin : l
  if (1) begin : u
`
	// The value, the type if it is one, and the name to have variables of.
	exprs := []struct{ value, typ, name string }{
		{"N", "", "N"}, {"L", "", "L"}, {"g + 1", "", "g"}, {"pk::PK", "", "PK"}, {"PK", "", "PK"}, {"EB", "", "EB"}, {"pk::EB", "", "pk"}, {"b.BW", "", "BW"},
		{"cf(N)", "", "N"}, {"cf(cf(L))", "", "L"}, {"cf(.k(N))", "", "k"}, {"A[1]", "", "A"}, {"K.a", "", "a"}, {"K[3:0]", "", "K"}, {"N[1:0]", "", "N"},
		{"$bits(w)", "", "w"}, {"$bits(v.a)", "", "a"}, {"$bits(arr[r])", "", "r"}, {"$bits(cf(r))", "", "r"}, {"$bits(h.m)", "", "m"}, {"$bits(Q)", "", "r"}, {"$bits(type(w))", "", "w"},
		{"$size(arr)", "", "arr"}, {"$size(arr, 1)", "", "arr"}, {"$high(v.a)", "", "a"}, {"$dimensions(arr)", "", "arr"}, {"$left(w)", "", "w"}, {"$unpacked_dimensions(sa[r])", "", "r"}, {"$clog2(N)", "", "N"}, {"$typename(w) == \"bit\"", "", "w"}, {"$clog2($bits(w))", "", "w"}, {"$countones(N)", "", "N"},
		{"type(w) == type(logic [7:0])", "", "w"}, {"type(w)'(3)", "", "w"}, {"type(w)'(N)", "", "N"}, {"type(v.a) != type(arr[r])", "", "a"}, {"int'(2.0)", "", "r"}, {"8'(N)", "", "N"}, {"N'(3)", "", "N"}, {"unsigned'(N)", "", "N"}, {"$unsigned(N)", "", "N"}, {"$signed(L)", "", "L"},
		{"s_t'{a: 4'd3, b: 4'd1}", "", "a"}, {"s_t'{a: N, default: 0}", "", "a"}, {"s_t'{int: 1, default: 0}", "", "r"}, {"{4'd1, 4'd2}", "", "r"}, {"{2{K.a}}", "", "a"}, {"{<<{8'h12}}", "", "r"},
		{"N > 2 ? 1 : 2", "", "N"}, {"(N inside {[1:3]}) + 1", "", "N"}, {"N && L", "", "L"}, {"-N", "", "N"}, {"str.len()", "", "len"}, {"S#({\"a\", \"b\"})::V", "", "s"},
		{"C#(N)::V", "", "N"}, {"C#(N, type(w))::V", "", "w"}, {"C#(C#(L)::V)::f(N)", "", "L"}, {"T1#(type(v.a))::B", "", "a"}, {"T1#(C#(N)::t)::B", "", "t"}, {"$bits(C#(N)::t)", "", "N"},
		{"", "type(w)", "w"}, {"", "type(v.a)", "a"}, {"", "type(arr[r])", "r"}, {"", "type(w + r)", "r"}, {"", "type(cf(r))", "r"}, {"", "type(h.m)", "m"}, {"", "type(e)", "e"}, {"", "type(int)", "r"},
		{"", "logic [N:0]", "N"}, {"", "logic [type(w)'(3):0]", "w"}, {"", "Q", "Q"}, {"", "s_t", "s_t"}, {"", "pk::lt", "lt"}, {"", "C#(N)", "N"}, {"", "C#(N)::t", "N"}, {"", "T1#(type(w))", "w"}, {"", "H", "H"}, {"", "string", "r"}, {"", "virtual bus#(N)", "N"},
	}
	places := []string{
		"initial r = C#%::V;", "localparam int X = C#%::V;", "int o; always_comb o = C#%::f(1);", "logic [(C#%::V != 9):0] x;",
		"C#%::t x;", "C#% c;", "C#% c = new;", "typedef C#% y; y c;", "typedef C#%::t y; y x;", "class X extends C#%; endclass X x;",
		"T2#(C#%) c;", "T1#(C#%::t) c;", "initial r = T1#(C#%::t)::B;", "function automatic C#%::t fn(); return C#%::V; endfunction", "initial begin C#%::t x; x = 0; end",
		"if (C#%::V != 99) begin : i int z; end",
	}
	n := 0
	for i, e := range exprs {
		lists := []string{"(" + e.value + ")", "(.p(" + e.value + "), .T(byte))"}
		if e.typ != "" {
			lists = []string{"(1, " + e.typ + ")", "(.T(" + e.typ + "))"}
		}
		for j, place := range places {
			for k := range 9 {
				hides, prefix := []string{"none", "outer", "later"}[k%3], []string{"", "$unit::", "pc::"}[k/3]
				if raceDetector && k != (i+j)%3+(i/3+j)%3*3 || prefix == "$unit::" && (strings.Contains(place, "extends") || strings.Contains(place, "begin C#")) {
					continue
				}
				list := lists[(i+j)%len(lists)]
				src := packages + classes
				if prefix == "pc::" {
					src = packages + "package pc;\n" + classes + "endpackage\nimport pc::H;\n"
				}
				if hides == "outer" && e.name != "H" { // which is declared there
					src += "int " + e.name + ";\n"
				}
				body := module + strings.ReplaceAll(place, "%", list)
				if names := []string{"C", "T1", "T2", "S"}; prefix != "" {
					body = strings.Replace(qualify(body, prefix, names), ";\n", ";\n  "+shadow(names, (i+j)%2 == 0)+"\n", 1)
				}
				src += body
				if hides == "later" {
					src += " int " + e.name + ";"
				}
				src += "\n  end end\nendmodule\nmodule top; bus #(5) b0 (); m #(4) u (b0); endmodule\n"
				if dir := os.Getenv("SVPARSE_DUMP"); dir != "" {
					if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("l%d.%d.%d.sv", i, j, k)), []byte(src), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				n++
				_, got := throughMessages(t, false, src)
				if len(got) > 0 {
					t.Errorf("%s with %s, prefix %q, %q %s: got %q", place, list, prefix, e.name, hides, got)
				}
			}
		}
	}
	t.Logf("%d sources", n)
}
