package driver

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A name that a wildcard import made visible may not be declared further down in
// the scope of the import (LRM 26.3), whichever scope that is.
func TestDeclarationsAfterAnImportedNameIsUsed(t *testing.T) {
	const pkg = "package p; int v; parameter int N = 3; typedef int T; localparam int L = 4; endpackage "
	scopes := map[string]string{
		"module":             `module c; import p::*; %s %s endmodule`,
		"module header":      `module c import p::*; (); %s %s endmodule`,
		"interface":          `interface c; import p::*; %s %s endinterface`,
		"program":            `program c; import p::*; %s %s endprogram`,
		"package":            `package c; import p::*; %s %s endpackage module m; endmodule`,
		"generate block":     `module c; if (1) begin : g import p::*; %s %s end endmodule`,
		"generate case":      `module c; case (1) 1: begin : g import p::*; %s %s end endcase endmodule`,
		"generate loop":      `module c; for (genvar i = 0; i < 2; i++) begin : g import p::*; %s %s end endmodule`,
		"unit":               `import p::*; %s %s module c; endmodule`,
		"function":           `module c; function automatic void f(); import p::*; %s %s endfunction endmodule`,
		"task":               `module c; task automatic f(); import p::*; %s %s endtask endmodule`,
		"procedural block":   `module c; initial begin import p::*; %s %s end endmodule`,
		"class in a module":  `module c; import p::*; class K; %s endclass %s endmodule`,
		"class in a block":   `module c; if (1) begin : g import p::*; class K; %s endclass %s end endmodule`,
		"class in a package": `package c; import p::*; class K; %s endclass %s endpackage module m; endmodule`,
		"block in a block":   `module c; if (1) begin : g import p::*; if (1) begin : h %s end %s end endmodule`,
	}
	for name, scope := range scopes {
		for _, d := range []struct{ name, use, decl string }{
			{"v", "int y = v;", "int v;"},
			{"N", "logic [N:0] y;", "parameter int N = 2;"},
			{"L", "logic [L:0] y;", "localparam int L = 2;"},
			{"T", "T y;", "typedef byte T;"},
			{"T", "logic [$bits(T)-1:0] y;", "localparam type T = byte;"},
		} {
			if strings.HasPrefix(d.decl, "parameter") && slices.Contains([]string{"function", "task", "procedural block"}, name) {
				continue // which is a localparam there (LRM 6.20.4)
			}
			src := pkg + fmt.Sprintf(scope, d.use, d.decl)
			want := []string{fmt.Sprintf("%q is declared after a reference made p::%s visible here (26.3)", d.name, d.name)}
			if got := specMessages(t, false, src); !slices.Equal(got, want) {
				t.Errorf("%s\ngot  %q\nwant %q", src, got, want)
			}
			// Above the use it is what the name means (LRM 26.3 b).
			if got := specMessages(t, false, pkg+fmt.Sprintf(scope, d.decl+" "+d.use, "")); strings.Contains(scope, "p::*; %s") && len(got) > 0 {
				t.Errorf("%s declared first\ngot  %q", src, got)
			}
		}
	}
	files := []string{pkg, "import p::*; int y = v;", "int v; module m; endmodule"}
	if got := specMessages(t, false, files...); len(got) != 1 || !strings.HasSuffix(got[0], "(26.3)") {
		t.Errorf("%q\ngot  %q", files, got)
	}
}

// The base of E is its type parameter, so a name in it or in a class within it
// may be a member of the base, and what the name means further out says nothing
// (LRM 8.13, 23.9). Another member of E, or a class with a known base, is no
// such matter.
func TestNamesThatAnUnknownBaseMayDeclare(t *testing.T) {
	const classes = "int N; class A #(int n = 1); localparam int V = n; endclass class G #(type T = int); T t; endclass class B #(int k = 4); localparam int N = k; endclass "
	design := func(params, body string) string {
		return classes + "class E #(type P = B#(3))" + params + " " + body + " endclass module top; E#(B#(9)) e; endmodule"
	}
	const notConstant, notType = `"N" is not a constant (11.2.1)`, `type parameter "T" of class "G" takes a type, not a value (6.20.3)`
	for _, tc := range []struct{ body, want string }{
		{"A#(N) h;", notConstant},
		{"localparam int q = A#(N)::V;", notConstant},
		{"logic [N:0] m;", notConstant},
		{"function int f(); logic [7:0] x; return x[N:0]; endfunction", notConstant},
		{"G#(N) g;", notType},
	} {
		inner := "class I; " + tc.body + " endclass"
		for _, body := range []string{tc.body, inner} {
			if got := specMessages(t, false, design(" extends P;", body)); len(got) != 0 {
				t.Errorf("%s\ngot  %q", body, got)
			}
			if got := specMessages(t, false, design(";", body)); !slices.Equal(got, []string{tc.want}) {
				t.Errorf("%s with no base\ngot  %q\nwant %q", body, got, tc.want)
			}
		}
	}
	// $random is no name of the base's.
	want := []string{"$random is not a constant function (11.2.1)"}
	if got := specMessages(t, false, design(" extends P;", "A#($random) h;")); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Only a type is a value for a type parameter (LRM 6.20.3).
func TestValuesGivenToATypeParameter(t *testing.T) {
	const classes = "function automatic int cf(int a); return a; endfunction typedef int it; class B #(int k = 4); typedef byte U; endclass class G #(type T = int); T t; endclass "
	want := []string{`type parameter "T" of class "G" takes a type, not a value (6.20.3)`}
	for _, e := range []string{"cf(1)", "cf(1) ? 1 : 2", "{2{1'b1}}", "int'(3)", "3", "(3)", "{1'b1}", "-1"} {
		if got := specMessages(t, false, classes+"module m; G#(.T("+e+")) g; endmodule"); !slices.Equal(got, want) {
			t.Errorf("%s: got %q", e, got)
		}
	}
	for _, e := range []string{"int", "it", "logic [3:0]", "type(cf(1))", "B#(3)", "B#(3)::U"} {
		if got := specMessages(t, false, classes+"module m; G#(.T("+e+")) g; endmodule"); len(got) != 0 {
			t.Errorf("%s: got %q", e, got)
		}
	}
}
