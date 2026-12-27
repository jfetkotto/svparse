package sema

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// Everywhere an enum can be written as a type, its names are declared in the
// scope around it (LRM 6.19, 23.9): they are found after it in that scope, and
// not before it (LRM 26.3) or outside. "«K:..»" is a use after, "«B:..»" one
// before, "«O:..»" one outside and "«C:..»" another declaration of A in the
// same scope. A position without one of them has no such place.
func TestEnumWrittenAsATypeDeclaresItsNames(t *testing.T) {
	const k, o = "«K:localparam int k = B;»", "\nmodule o; «O:localparam int k = B;» endmodule"
	for name, src := range map[string]string{
		"type parameter default":   "module m #(«B:int e = B,» type T = enum {A, B}«C:, int A = 1»); " + k + " endmodule" + o,
		"parameter type":           "module m #(«B:int e = B,» parameter enum {A, B} p = B«K: »«C:, int A = 1»); endmodule" + o,
		"parameter value":          "module m #(«B:int e = B,» int p = $bits(enum {A, B})); " + k + " «C:int A;» endmodule" + o,
		"port":                     "module m («B:input int e = B,» input enum {A, B} p«C:, input int A»); " + k + " endmodule" + o,
		"port of several names":    "module m (input enum {A, B} p, q); " + k + " «C:int A;» endmodule" + o,
		"port outside the header":  "module m (p); «B:localparam int e = B;» input enum {A, B} p; " + k + " «C:int A;» endmodule" + o,
		"port dimension":           "module m («B:input int e = B,» input logic p [$bits(enum {A, B})]); " + k + " «C:int A;» endmodule" + o,
		"struct member":            "module m; struct packed {«B:logic [B:0] e;» enum logic {A, B} f; «K:logic [B:0] g;» «C:enum logic {A, D} h;»} s; «O:localparam int k = B;» endmodule",
		"localparam":               "module m; «B:localparam int e = B;» localparam type T = enum {A, B}; " + k + " «C:int A;» endmodule" + o,
		"type operator":            "module m; «B:localparam int e = B;» localparam type T = type(enum {A, B}); " + k + " «C:int A;» endmodule" + o,
		"typedef dimension":        "module m; «B:localparam int e = B;» typedef int t [$bits(enum {A, B})]; " + k + " «C:int A;» endmodule" + o,
		"interface":                "interface m #(type T = enum {A, B}); " + k + " «C:int A;» endinterface" + o,
		"program":                  "program m (input enum {A, B} p); " + k + " «C:int A;» endprogram" + o,
		"class parameter":          "class m #(«B:int e = B,» type T = enum {A, B}); " + k + " «C:int A;» endclass" + o,
		"class extends":            "class b #(type T = int); endclass class m extends b #(enum {A, B}); " + k + " «C:int A;» endclass" + o,
		"function argument":        "module m; function int f(«B:int e = B,» enum {A, B} x«C:, int A»); «K:return B;» endfunction «O:localparam int k = B;» endmodule",
		"task argument":            "module m; task f; input enum {A, B} x; «K:int v = B;» «C:int A;» endtask «O:localparam int k = B;» endmodule",
		"return type":              "module m; «B:localparam int e = B;» function enum {A, B} f(int x); «K:return B;» endfunction " + k + " «C:int A;» endmodule" + o,
		"generate if":              "module m; «B:localparam int e = B;» if ($bits(enum {A, B}) == 32) begin : g " + k + " end " + k + " «C:int A;» endmodule" + o,
		"generate case":            "module m; «B:localparam int e = B;» case ($bits(enum {A, B})) 32: begin : g " + k + " end endcase " + k + " «C:int A;» endmodule" + o,
		"generate loop":            "module m; «B:localparam int e = B;» for (genvar i = 0; i < $bits(enum {A, B}); i += 32) begin : g " + k + " end " + k + " «C:int A;» endmodule" + o,
		"loop with a declaration":  "module m; int v; initial begin «B:v = B;» for (enum {A, B} f = A; f != B«K: »; f = B«K: ») begin «K:v = B;» end «O:v = B;» end endmodule",
		"loop with none":           "module m; int v; initial begin «B:v = B;» for (v = 0; v < $bits(enum {A, B}); v++) begin «K:v = B;» end «K:v = B;» end «O:localparam int k = B;» endmodule",
		"statement":                "module m; int v; initial begin «B:v = B;» v = $bits(enum {A, B}); «K:v = B;» «C:v = $bits(enum {A, D});» end «O:localparam int k = B;» endmodule",
		"constraint":               "class c; rand int x; constraint l { x < $bits(enum {A, B}); «K:x > B;» } «O:localparam int k = B;» endclass",
		"property argument":        "module m; logic c; property p(enum {A, B} x); @(posedge c) x == B«K: »; endproperty «O:localparam int k = B;» endmodule",
		"let argument":             "module m; let l(enum {A, B} x) = x + B«K: »; int v = l(0); «O:localparam int k = B;» endmodule",
		"randsequence production":  "module m; int v; initial begin randsequence (a) a : b; enum {A, B} b : { «K:v = B;» }; endsequence «O:v = B;» end endmodule",
		"override of an instance":  "module s #(type T = int); endmodule module m; «B:localparam int e = B;» s #(.T(enum {A, B})) u(); " + k + " «C:int A;» endmodule" + o,
		"connection of a port":     "module s (input int i); endmodule module m; «B:localparam int e = B;» s u(.i($bits(enum {A, B}))); " + k + " «C:int A;» endmodule" + o,
		"compilation unit":         "«B:localparam int e = B;» localparam type T = enum {A, B}; «C:int A;» module o; " + k + " endmodule",
		"package":                  "package p; «B:localparam int e = B;» localparam type T = enum {A, B}; «C:int A;» endpackage module o; «K:localparam int k = p::B;» «O:localparam int k = B;» endmodule",
		"class method return type": "class c; function enum {A, B} f(int x); «K:return B;» endfunction " + k + " «C:int A;» endclass" + o,
	} {
		for _, use := range "KBOC" {
			text, has := onlyUses(src, use)
			if !has {
				continue
			}
			c := compile(t, Options{}, map[string]string{"t.sv": text}, "t.sv")
			m := c.Model()
			var ds []diag.Diagnostic
			ds = append(append(append(ds, c.Diagnostics()...), m.Diagnostics()...), m.CheckNames()...)
			got := ""
			for _, d := range ds {
				if d.Code == "undeclared-identifier" || d.Code == "duplicate-declaration" {
					got = d.Code
				}
			}
			want := map[rune]string{'K': "", 'B': "undeclared-identifier", 'O': "undeclared-identifier", 'C': "duplicate-declaration"}[use]
			if got != want {
				t.Errorf("%s, %c: got %q, want %q\n%s\n%v", name, use, got, want, text, ds)
			}
		}
	}
}

var marked = regexp.MustCompile("«(.):([^»]*)»")

// onlyUses keeps the text of the places marked "«use:text»" and drops that of
// the others.
func onlyUses(src string, use rune) (string, bool) {
	has := false
	return marked.ReplaceAllStringFunc(src, func(s string) string {
		if m := marked.FindStringSubmatch(s); m[1] == string(use) {
			has = true
			return m[2]
		}
		return ""
	}), has
}

// Two headers may use the same names (LRM 23.9), and so may two places with
// names of their own (see holderKind).
func TestEnumsOfTheSameNamesDoNotMeet(t *testing.T) {
	for _, src := range []string{
		"module a (input enum {A, B} p); endmodule module b (input enum {A, B} p); endmodule",
		"module m; function int f(enum {A, B} x); return A; endfunction function int g(enum {A, B} x); return B; endfunction endmodule",
		"module m; int v; initial begin for (enum {A, B} s = A; s != B; s = B) v = A; for (enum {A, B} s = A; s != B; s = B) v = A; end endmodule",
		"class c; rand int x; constraint k { x < $bits(enum {A, B}); } constraint l { x < $bits(enum {A, B}); } endclass",
		"module m; struct {enum {A, B} e;} s; struct {enum {A, B} e;} t; endmodule",
		"module m; int q[$], r[$]; initial begin r = q.find(x) with (x > $bits(enum {A, B})); r = q.find(x) with (x < $bits(enum {A, B})); end endmodule",
		"module m; int v; initial begin randsequence (a) enum {A, B} a : { v = A; }; endsequence randsequence (a) enum {A, B} a : { v = A; }; endsequence end endmodule",
	} {
		c := compile(t, Options{}, map[string]string{"t.sv": src}, "t.sv")
		m := c.Model()
		if ds := append(append(c.Diagnostics(), m.Diagnostics()...), m.CheckNames()...); len(ds) != 0 {
			t.Errorf("%s: %v", src, ds)
		}
	}
}

// What a language server asks of a name declared in a header: the symbol is
// the member, at its place in the header in UTF-16 columns, with its type and
// value, and it is among the names of the scope. Nothing depends on whether a
// diagnostics pass came first.
func TestQueriesOfAnEnumInAHeader(t *testing.T) {
	const src = "module m #(int W = 3, type T = /* \U0001F600 */ enum {A = W, B})\n  (input enum {C = 9, D} p);\n  int v;\n  assign v = B + D;\nendmodule\n"
	for _, checked := range []bool{false, true} {
		c := compile(t, Options{}, map[string]string{"t.sv": src}, "t.sv")
		m := c.Model()
		if checked {
			m.CheckNames()
			m.CheckStatements()
		}
		def, _ := c.Lookup("m")
		s, ok := m.DefinitionScope(def)
		if !ok {
			t.Fatal("no scope")
		}
		var names []string
		for _, sym := range s.Symbols() {
			names = append(names, sym.Name)
		}
		for _, n := range []string{"A", "B", "C", "D"} {
			if !slices.Contains(names, n) {
				t.Errorf("%s is not among the names of the module: %v", n, names)
			}
		}
		for _, want := range []struct {
			name      string
			line, col int
			value     string
		}{{"B", 0, 53, "32'sh00000004"}, {"D", 1, 22, "32'sh0000000a"}} {
			var use *ast.Ident
			ast.Inspect(def.Decl, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == want.name {
					use = id
				}
				return true
			})
			if use == nil {
				t.Fatalf("no use of %s", want.name)
			}
			sym := s.LookupAt(want.name, use.Pos()).Symbol
			if sym == nil || sym.Kind != SymEnumMember {
				t.Fatalf("%s: %v", want.name, sym)
			}
			if p := sym.Pos(); p.Line != want.line || p.Character != want.col {
				t.Errorf("%s is at %d:%d, want %d:%d", want.name, p.Line, p.Character, want.line, want.col)
			}
			be, ds := m.Query(s, use)
			if len(ds) != 0 {
				t.Errorf("%s: %v", want.name, ds)
			}
			if _, ok := Resolve(be.Type()).(*Enum); !ok {
				t.Errorf("%s has type %v", want.name, be.Type())
			}
			if v, ds := m.Eval(s, use, nil); len(ds) != 0 || v.String() != want.value {
				t.Errorf("%s = %v %v, want %s", want.name, v, ds, want.value)
			}
		}
	}
}

// A model built from the one before an edit of another file has what one built
// from nothing has of the enums in the file it keeps.
func TestIncrementalModelKeepsEnumsInHeaders(t *testing.T) {
	const kept = "module a #(int n = 9, type T = enum {A, B}, type U = enum {N = n}) (input struct packed {enum logic {C, D} e;} p); localparam int x = B; int v; initial begin v = $bits(enum {E = 4, F}); v = F + $bits(enum {G = $bits(v)}); end for (genvar i = 0; i < $bits(enum {H, I}); i += 32) begin : g localparam int y = I; end endmodule\n"
	srcs := map[string]string{"a.sv": kept, "b.sv": "module b; a u(); endmodule\n"}
	files := incrementalFiles(t, srcs)
	prev := compileFrom(Options{}, nil, files)
	modelShape(prev)
	srcs["b.sv"] = "module b; a u(); logic q; endmodule\n"
	next := incrementalFiles(t, srcs)
	next[0] = files[0]
	inc, scratch := compileFrom(Options{}, prev, next), compileFrom(Options{}, nil, next)
	if a, b := modelShape(inc), modelShape(scratch); a != b || strings.Contains(a, "diag") {
		t.Errorf("incremental:\n%s\nscratch:\n%s", a, b)
	}
	if inc.Model().ReusedFiles() != 1 {
		t.Errorf("%d files reused, want 1", inc.Model().ReusedFiles())
	}
	if a, b := len(inc.Model().ownEnums), len(scratch.Model().ownEnums); a != b || a == 0 {
		t.Errorf("%d scopes with enums to judge, %d from nothing", a, b)
	}
	if a, b := len(inc.Model().enumsIn), len(scratch.Model().enumsIn); a != b || a == 0 {
		t.Errorf("%d enums noted, %d from nothing", a, b)
	}
}

// An unfinished header leaves a model that can be asked anything.
func TestUnfinishedEnumsInHeaders(t *testing.T) {
	for _, src := range []string{
		"module m #(type T = enum { A", "module m #(type T = enum { A,", "module m #(type T = enum", "module m (input enum { A = ",
		"module m; for (genvar i = 0; i < $bits(enum { A", "class c #(type T = enum { A = A", "module m; function enum { A } f(enum {",
		"module m #(type T = enum { A = B, B = A }) (); int x = A; endmodule", "module m; struct { enum { A } a; enum { A", "enum { A } x, y; enum { A",
	} {
		toks, _ := preprocessor.Preprocess("t.sv", src, nil)
		f, _ := parser.Parse("t.sv", toks)
		c := NewCompilation(Options{})
		c.AddFile(f)
		m := c.Model()
		m.CheckNames()
		m.CheckStatements()
		for _, d := range f.Decls {
			if s, ok := m.ScopeOf(d); ok {
				ast.Inspect(d, func(n ast.Node) bool {
					if e, ok := n.(ast.Expr); ok {
						m.Query(s, e)
					}
					return true
				})
			}
		}
	}
}
