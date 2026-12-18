package parser

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// parseDecls preprocesses and parses src, returning every preprocessor and
// parser error together.
func parseDecls(t *testing.T, src string) (*ast.File, []string) {
	t.Helper()
	toks, ppErrs := preprocessor.Preprocess("t.sv", src, nil)
	f, errs := Parse("t.sv", toks)
	var msgs []string
	for _, e := range ppErrs {
		msgs = append(msgs, e.Message)
	}
	for _, e := range errs {
		msgs = append(msgs, e.Message)
	}
	return f, msgs
}

// find returns the first node of type T in f.
func find[T ast.Node](f *ast.File) (found T, ok bool) {
	ast.Inspect(f, func(n ast.Node) bool {
		if v, isT := n.(T); isT && !ok {
			found, ok = v, true
		}
		return !ok
	})
	return found, ok
}

// TestNoPendingSpanInTheCorpus walks every vendored file: fillExprs must have
// replaced each placeholder the declaration parser left.
func TestNoPendingSpanInTheCorpus(t *testing.T) {
	exprs := 0
	needCorpus(t)
	err := filepath.WalkDir(corpusDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(corpusDir, path)
		toks, _ := preprocessor.Preprocess(rel, string(data), corpusIncludeResolver{})
		f, _ := Parse(rel, toks)
		ast.Inspect(f, func(n ast.Node) bool {
			if _, ok := n.(*pendingSpan); ok {
				t.Errorf("%s:%d: a captured span was never parsed", rel, n.Pos().Line+1)
			}
			if _, ok := n.(ast.Expr); ok {
				exprs++
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if exprs < 3000 {
		t.Fatalf("only %d expressions seen: the walk is broken", exprs)
	}
}

func TestFillMalformedSpanBecomesBadExprAndIsReported(t *testing.T) {
	// "1 + * 2" cannot be an expression: the tree keeps it as one bad span.
	f, errs := parseDecls(t, "module m; localparam int P = 1 + * 2; endmodule")
	if len(errs) != 1 {
		t.Fatalf("want one error for a malformed expression, got %v", errs)
	}
	p, ok := find[*ast.Parameter](f)
	if !ok {
		t.Fatal("no parameter")
	}
	bad, isBad := p.DefaultExpr.(*ast.BadExpr)
	if !isBad {
		t.Fatalf("DefaultExpr = %T, want *ast.BadExpr", p.DefaultExpr)
	}
	if len(bad.Tokens) != 4 {
		t.Fatalf("BadExpr covers %d tokens, want 4", len(bad.Tokens))
	}
	if bad.Pos().Character != bad.Tokens[0].Character {
		t.Errorf("BadExpr starts at %d, want the span start %d", bad.Pos().Character, bad.Tokens[0].Character)
	}
}

func TestFillDimensions(t *testing.T) {
	f, errs := parseDecls(t, `module m;
  int wild [*];
  logic [W-1:0] range;
  logic lone [N];
  logic queue [$];
  logic [3:0][7:0] two;
endmodule`)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got := dropFileLine(ast.Dump(f))
	want := `(module m
  (variable wild <int> [*])
  (variable range <logic [(- W 1):0]>)
  (variable lone <logic> [(type-or-expr N)])
  (variable queue <logic> [$])
  (variable two <logic [3:0] [7:0]>))`
	if got != want {
		t.Errorf("dimension dump\n got:\n%s\nwant:\n%s", got, want)
	}

	w, _ := find[*ast.Variable](f)
	if !w.UnpackedDims[0].Wildcard || w.UnpackedDims[0].LeftExpr != nil {
		t.Errorf("wildcard dimension = %+v: want Wildcard with no expression and the raw * kept", w.UnpackedDims[0])
	}
}

func TestFillSharedTypeDimensionsAreIndependentNodes(t *testing.T) {
	// "logic [W-1:0] a, b;" gives a and b equal Types sharing one dimension
	// array. Each must own its expression nodes, or the tree is a graph.
	f, _ := parseDecls(t, "module m; logic [W-1:0] a, b; endmodule")
	var vars []*ast.Variable
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok {
			vars = append(vars, v)
		}
		return true
	})
	if len(vars) != 2 {
		t.Fatalf("got %d variables", len(vars))
	}
	a, b := vars[0].Type.PackedDims[0].LeftExpr, vars[1].Type.PackedDims[0].LeftExpr
	if a == nil || b == nil || a == b {
		t.Fatalf("expression nodes must be distinct, got %p and %p", a, b)
	}
	if ast.Dump(a) != ast.Dump(b) {
		t.Errorf("but equal in content: %s vs %s", ast.Dump(a), ast.Dump(b))
	}
}

func TestFillTypeParameterDefaultsAreTypes(t *testing.T) {
	f, errs := parseDecls(t, "module m #(parameter type T = int, parameter type U = foo_t, parameter int N = 4) (); endmodule")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	var got []string
	ast.Inspect(f, func(n ast.Node) bool {
		if p, ok := n.(*ast.Parameter); ok {
			got = append(got, p.Name+"="+strings.TrimSpace(ast.Dump(p.DefaultExpr)))
		}
		return true
	})
	want := "T=<int> U=(type-or-expr foo_t) N=4"
	if strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", strings.Join(got, " "), want)
	}
}

func TestFillInstantiationParamsAndConnections(t *testing.T) {
	f, errs := parseDecls(t, "module m; leaf #(.W(8), .T(int), 3) u (.clk(clk), .d(a + 1), .e(), .*); endmodule")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	inst, _ := find[*ast.Instantiation](f)
	var overrides, conns []string
	for _, o := range inst.ParamOverrides {
		overrides = append(overrides, o.Name+":"+strings.TrimSpace(ast.Dump(o.ValueExpr)))
	}
	for _, c := range inst.Instances[0].Connections {
		conns = append(conns, c.Name+":"+strings.TrimSpace(dumpOrNil(c.ConnExpr)))
	}
	if got, want := strings.Join(overrides, " "), "W:8 T:<int> :3"; got != want {
		t.Errorf("overrides %q, want %q", got, want)
	}
	if got, want := strings.Join(conns, " "), "clk:clk d:(+ a 1) e:<nil> :<nil>"; got != want {
		t.Errorf("connections %q, want %q", got, want)
	}
}

func dumpOrNil(e ast.Expr) string {
	if e == nil {
		return "<nil>"
	}
	return ast.Dump(e)
}

func TestFillClassExtendsArguments(t *testing.T) {
	f, errs := parseDecls(t, "class c extends base(1, x + 2); endclass")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	c, _ := find[*ast.Class](f)
	if len(c.ExtendsArgExprs) != 2 {
		t.Fatalf("got %d argument expressions, want 2", len(c.ExtendsArgExprs))
	}
	if got := strings.TrimSpace(ast.Dump(c.ExtendsArgExprs[1])); got != "(+ x 2)" {
		t.Errorf("second argument = %s", got)
	}
	if !strings.Contains(ast.Dump(c), "extends-args=[1 (+ x 2)]") {
		t.Errorf("dump: %s", ast.Dump(c))
	}
}

func TestFillEnumValuesAndDefaults(t *testing.T) {
	f, errs := parseDecls(t, `module m;
  typedef enum { A = 1, B = A + 1 } e_t;
  function int f(int x = 3, y = x * 2); endfunction
endmodule`)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	var got []string
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.EnumMember:
			got = append(got, n.Name+"="+strings.TrimSpace(dumpOrNil(n.ValueExpr)))
		case *ast.Arg:
			got = append(got, n.Name+"="+strings.TrimSpace(dumpOrNil(n.DefaultExpr)))
		}
		return true
	})
	if want := "A=1 B=(+ A 1) x=3 y=(* x 2)"; strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", strings.Join(got, " "), want)
	}
}

// dropFileLine strips the "(file ...)" wrapper from a Dump of a single
// top-level declaration, leaving that declaration's own dump with its
// indentation reduced by one level and the file's closing parenthesis gone.
func dropFileLine(dump string) string {
	lines := strings.Split(strings.TrimRight(dump, "\n"), "\n")
	body := lines[1:]
	for i, l := range body {
		body[i] = strings.TrimPrefix(l, "  ")
	}
	out := strings.Join(body, "\n")
	return strings.TrimSuffix(out, ")")
}

// TestFillAggregateTypeParameterValues parses a struct, union or enum written
// in place as a type parameter's default (LRM A.2.2.1), as cva6 writes
// "localparam type req_t = struct packed { ... }".
func TestFillAggregateTypeParameterValues(t *testing.T) {
	f, errs := parseDecls(t, `module m #(parameter type T = enum logic [1:0] { A, B });
  localparam type req_t = struct packed { logic [3:0] a; logic v; };
  localparam type u_t = union packed { logic [1:0] x; logic [1:0] y; } [2];
endmodule`)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	var got []string
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Parameter:
			got = append(got, strings.TrimSpace(ast.Dump(n.DefaultExpr)))
		}
		return true
	})
	for _, g := range got {
		if strings.Contains(g, "bad") {
			t.Errorf("unparsed type value: %s", g)
		}
	}
	if len(got) != 3 {
		t.Errorf("got %d values: %q", len(got), got)
	}
}

// TestTypedefFromInterfacePort parses "typedef port.type_t name;" (LRM
// 25.10), as tnoc's interfaces take types from a types interface port.
func TestTypedefFromInterfacePort(t *testing.T) {
	f, errs := parseDecls(t, "interface dec_if (types_if types); typedef types.id_t id_t; id_t id; endinterface")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	td, ok := find[*ast.Typedef](f)
	if !ok {
		t.Fatal("no typedef")
	}
	alias, ok := td.Underlying.(*ast.TypeAlias)
	if !ok || td.Name != "id_t" || alias.Type.InterfacePort != "types" || alias.Type.Name != "id_t" {
		t.Fatalf("got %s", ast.Dump(td))
	}
}

// An element of an array of interfaces is selected before the dot (LRM 6.18),
// and a dimensioned alias is still an alias.
func TestTypedefFromInterfaceArrayElement(t *testing.T) {
	f, errs := parseDecls(t, "module m (bus b [1:0][N]); typedef b[1][N-1].id_t id_t; typedef foo_t [3:0] bar_t; endmodule")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got := ast.Dump(f)
	for _, want := range []string{"b [1] [(- N 1)].id_t", "foo_t [3:0]"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
	var names []string
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			names = append(names, id.Name)
		}
		return true
	})
	if !slices.Contains(names, "N") {
		t.Errorf("the select is not walked: %v", names)
	}
}

// TestConditionalInRangeBound keeps a conditional's ':' inside a dimension's
// bound (LRM 11.4.11), as bsg_defines' `BSG_SAFE_MINUS expands to one.
func TestConditionalInRangeBound(t *testing.T) {
	f, errs := parseDecls(t, "module m; logic [(a < 2) ? 0 : (a - 2):0] x; logic [b ? c ? 1 : 2 : 3:0] y; endmodule")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got := ast.Dump(f)
	for _, want := range []string{
		"(variable x <logic [(?: (paren (< a 2)) 0 (paren (- a 2))):0]>)",
		"(variable y <logic [(?: b (?: c 1 2) 3):0]>)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
}
