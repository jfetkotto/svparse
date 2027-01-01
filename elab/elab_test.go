package elab

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

func compile(t testing.TB, files map[string]string) *sema.Compilation {
	t.Helper()
	c := sema.NewCompilation(sema.Options{})
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		toks, _ := preprocessor.Preprocess(p, files[p], nil)
		f, errs := parser.Parse(p, toks)
		if len(errs) != 0 {
			t.Fatalf("%s: parse errors %+v", p, errs)
		}
		c.AddFile(f)
	}
	return c
}

func elaborate(t testing.TB, src string, opts Options) (*Design, []diag.Diagnostic) {
	t.Helper()
	return Elaborate(context.Background(), compile(t, map[string]string{"t.sv": src}), opts)
}

func mustElab(t testing.TB, src string, opts Options) *Design {
	t.Helper()
	d, ds := elaborate(t, src, opts)
	if len(ds) != 0 {
		t.Fatalf("diagnostics: %v", ds)
	}
	return d
}

// tree prints the hierarchy as indented "path kind" lines.
func tree(d *Design) string {
	var sb strings.Builder
	var rec func(n *Node, depth int)
	rec = func(n *Node, depth int) {
		kind := ""
		if n.Def != nil {
			kind = " : " + n.Def.Name
		}
		sb.WriteString(strings.Repeat("  ", depth) + n.Name + kind + "\n")
		for _, c := range n.Children {
			rec(c, depth+1)
		}
	}
	for _, t := range d.Tops {
		rec(t, 0)
	}
	return sb.String()
}

func paramStr(n *Node, name string) string {
	p, ok := n.Param(name)
	if !ok {
		return "<none>"
	}
	if p.IsType {
		if p.TypeValue == nil {
			return "<notype>"
		}
		return p.TypeValue.String()
	}
	if !p.Valid {
		return "<invalid>"
	}
	return p.Value.String()
}

func TestTopNameSharedWithNestedModule(t *testing.T) {
	d, ds := elaborate(t, `module leaf; $error("top leaf"); endmodule
module outer;
  module leaf; endmodule
  leaf u();
  ordinary v();
endmodule
module ordinary; endmodule`, Options{})
	want := "leaf : leaf\nouter : outer\n  u : leaf\n  v : ordinary\n"
	if got := tree(d); got != want {
		t.Errorf("tree = %q, want %q", got, want)
	}
	if len(ds) != 1 || ds[0].Range.Line != 0 || ds[0].Code != diag.CodeElaborationTask || !strings.Contains(ds[0].Message, "top leaf") {
		t.Errorf("diagnostics = %v, want the top leaf's error", ds)
	}
}

func TestHierarchyAndTops(t *testing.T) {
	d := mustElab(t, `module top; leaf a(); mid m(); endmodule
module mid; leaf b(), c(); endmodule
module leaf; endmodule
module other_top; endmodule`, Options{})
	want := `top
  a : leaf
  m : mid
    b : leaf
    c : leaf
other_top
`
	want = strings.ReplaceAll(want, "top\n  a", "top : top\n  a")
	want = strings.ReplaceAll(want, "other_top\n", "other_top : other_top\n")
	want = strings.Replace(want, "    b : leaf", "    b : leaf", 1)
	got := tree(d)
	if !strings.Contains(got, "top : top\n  a : leaf\n  m : mid\n    b : leaf\n    c : leaf\n") || !strings.Contains(got, "other_top : other_top\n") {
		t.Errorf("tree:\n%s", got)
	}
	if d.Count != 6 {
		t.Errorf("Count = %d", d.Count)
	}
	if n := d.Find("top.m.c"); n == nil || n.Path() != "top.m.c" || n.Def.Name != "leaf" || n.Parent.Name != "m" {
		t.Errorf("Find: %v", n)
	}
	if d.Find("top.nope") != nil || d.Find("nope") != nil {
		t.Error("Find of a missing path")
	}
	visited := 0
	d.Walk(func(*Node) bool { visited++; return true })
	if visited != 6 {
		t.Errorf("Walk visited %d", visited)
	}
	// Explicit tops replace the detected ones.
	d2 := mustElab(t, `module top; leaf a(); endmodule module leaf; endmodule`, Options{Tops: []string{"leaf"}})
	if len(d2.Tops) != 1 || d2.Tops[0].Name != "leaf" || len(d2.Tops[0].Children) != 0 {
		t.Errorf("explicit top: %s", tree(d2))
	}
}

func TestParameterResolution(t *testing.T) {
	d := mustElab(t, `module top;
  leaf #(4) pos();
  leaf #(.W(6), .D(3)) named();
  leaf #(.W(8)) dep();
  leaf dflt();
  typed #(.R(2), .B(300)) ty();
  untypedm #(4'd3) ut();
  hdr #(.A(1)) hd();
endmodule
module leaf #(parameter W = 2, parameter D = W * 2);
  localparam L = D + 1;
endmodule
module typed #(parameter real R = 1.5, parameter byte B = 1, parameter string S = "s"); endmodule
module untypedm #(parameter P = 8); endmodule
module hdr #(parameter A = 0); parameter BODY = 5; localparam LP = A + BODY; endmodule`, Options{})
	for path, want := range map[string]string{
		"top.pos.W": "32'sh00000004", "top.pos.D": "32'sh00000008", "top.pos.L": "32'sh00000009",
		"top.named.W": "32'sh00000006", "top.named.D": "32'sh00000003", "top.named.L": "32'sh00000004",
		"top.dep.D": "32'sh00000010", "top.dflt.W": "32'sh00000002", "top.dflt.L": "32'sh00000005",
		"top.ty.R": "2", "top.ty.B": "8'sh2c", "top.ty.S": `"s"`,
		"top.ut.P": "4'h3", // an untyped parameter takes the type of its value
		"top.hd.A": "32'sh00000001", "top.hd.BODY": "32'sh00000005", "top.hd.LP": "32'sh00000006",
	} {
		i := strings.LastIndex(path, ".")
		n := d.Find(path[:i])
		if n == nil {
			t.Fatalf("no node %s", path[:i])
		}
		if got := paramStr(n, path[i+1:]); got != want {
			t.Errorf("%s = %s, want %s", path, got, want)
		}
	}
	p, _ := d.Find("top.pos").Param("W")
	if !p.Overridden || p.Local {
		t.Errorf("W: %+v", p)
	}
	if l, _ := d.Find("top.pos").Param("L"); !l.Local {
		t.Error("L is local")
	}
	if b, _ := d.Find("top.hd").Param("BODY"); !b.Local {
		t.Error("a body parameter of a module with a parameter port list is local")
	}
	if dd, _ := d.Find("top.dflt").Param("W"); dd.Overridden {
		t.Error("default is not an override")
	}
}

func TestOverridesSeeTheirOwnScope(t *testing.T) {
	// The value is written in the parent: it uses the parent's parameters, not
	// the child's.
	d := mustElab(t, `module top #(parameter W = 3);
  leaf #(.W(W + 10), .D(W)) u();
endmodule
module leaf #(parameter W = 1, parameter D = 1); endmodule`, Options{})
	u := d.Find("top.u")
	if paramStr(u, "W") != "32'sh0000000d" || paramStr(u, "D") != "32'sh00000003" {
		t.Errorf("W=%s D=%s", paramStr(u, "W"), paramStr(u, "D"))
	}
	// Overriding a top's own parameter is not possible, but its default is its value.
	if paramStr(d.Tops[0], "W") != "32'sh00000003" {
		t.Errorf("top W = %s", paramStr(d.Tops[0], "W"))
	}
	// Parameters flow down several levels.
	d2 := mustElab(t, `module top; a #(.N(2)) u(); endmodule
module a #(parameter N = 1); b #(.M(N * 3)) v(); endmodule
module b #(parameter M = 1); c #(M + 1) w(); endmodule
module c #(parameter K = 0); endmodule`, Options{})
	if got := paramStr(d2.Find("top.u.v.w"), "K"); got != "32'sh00000007" {
		t.Errorf("K = %s", got)
	}
}

func TestDefparam(t *testing.T) {
	d := mustElab(t, `module top;
  defparam u.W = 7;
  defparam m.inner.W = 9;
  defparam m.D = 4;
  leaf u();
  leaf #(.W(1)) v();
  mid m();
  defparam v.W = 2;
endmodule
module mid #(parameter D = 1); leaf inner(); endmodule
module leaf #(parameter W = 1); endmodule`, Options{})
	for path, want := range map[string]string{
		"top.u": "32'sh00000007", "top.v": "32'sh00000002", // a defparam beats a #() override
		"top.m.inner": "32'sh00000009",
	} {
		if got := paramStr(d.Find(path), "W"); got != want {
			t.Errorf("%s.W = %s, want %s", path, got, want)
		}
	}
	if got := paramStr(d.Find("top.m"), "D"); got != "32'sh00000004" {
		t.Errorf("m.D = %s", got)
	}
	// A defparam written in a child reaches only below it, and a defparam of an
	// unknown parameter is reported.
	_, ds := elaborate(t, "module top; defparam u.NOPE = 1; leaf u(); endmodule module leaf #(parameter W = 1); endmodule", Options{})
	if len(ds) != 1 || ds[0].Code != diag.CodeUnknownParameter {
		t.Errorf("defparam to an unknown parameter: %v", ds)
	}
}

func TestInstanceArrays(t *testing.T) {
	d := mustElab(t, `module top #(parameter N = 3);
  leaf a[N-1:0] ();
  leaf b[2] ();
  leaf c[0:1][1:0] ();
  leaf s();
endmodule
module leaf; endmodule`, Options{})
	var names []string
	for _, c := range d.Tops[0].Children {
		names = append(names, c.Name)
	}
	want := "a[2],a[1],a[0],b[0],b[1],c[0][1],c[0][0],c[1][1],c[1][0],s"
	if strings.Join(names, ",") != want {
		t.Errorf("elements:\n got %s\nwant %s", strings.Join(names, ","), want)
	}
	if d.Find("top.a[1]") == nil {
		t.Error("Find with an index")
	}
	if d.Count != 11 {
		t.Errorf("Count = %d", d.Count)
	}
}

func TestGenerateIterationBoundary(t *testing.T) {
	const two = "  g[0]\n  g[1]\n"
	for _, tc := range []struct {
		cond, blocks string
		excess       bool
	}{
		{"i < 0", "", false},
		{"i < 1", "  g[0]\n", false},
		{"i < 2", two, false},
		{"i < 3", two, true},
		{"1", two, true},
	} {
		t.Run(tc.cond, func(t *testing.T) {
			src := "module top; for (genvar i = 0; " + tc.cond + "; i++) begin : g wire a; end endmodule"
			d, ds := elaborate(t, src, Options{MaxGenerateIters: 2})
			if got, want := tree(d), "top : top\n"+tc.blocks; got != want {
				t.Errorf("hierarchy = %q, want %q", got, want)
			}
			if tc.excess {
				if len(ds) != 1 || ds[0].Code != diag.CodeGenerateLimit || ds[0].Clause != "" {
					t.Errorf("want one generate limit diagnostic, got %v", ds)
				}
			} else if len(ds) != 0 {
				t.Errorf("unexpected diagnostics: %v", ds)
			}
		})
	}
}

func TestUnknownGenvarAtIterationLimit(t *testing.T) {
	for _, value := range []string{"32'bx", "32'bz"} {
		t.Run(value, func(t *testing.T) {
			src := "module top; for (genvar i = 4; i > 0; i = (i == 2 ? " + value + " : i - 2)) begin : g wire a; end endmodule"
			d, ds := elaborate(t, src, Options{MaxGenerateIters: 2})
			if got, want := tree(d), "top : top\n  g[4]\n  g[2]\n"; got != want {
				t.Errorf("hierarchy = %q, want %q", got, want)
			}
			if len(ds) != 1 || ds[0].Code != diag.CodeNotConstant || ds[0].Clause != "27.4" {
				t.Errorf("want one invalid genvar diagnostic, got %v", ds)
			}
		})
	}
}

func TestGenvarDiscardsUnknownHighBits(t *testing.T) {
	const src = `module top;
  for (genvar i = {1'bx, 32'd0}; 0; i++) begin : g end
  for (genvar j = 0; j == 0; j = {1'bz, 32'd1}) begin : h end
endmodule`
	d := mustElab(t, src, Options{MaxGenerateIters: 1})
	if got, want := tree(d), "top : top\n  h[0]\n"; got != want {
		t.Errorf("hierarchy = %q, want %q", got, want)
	}
}

func TestGenerateIfAndCase(t *testing.T) {
	d := mustElab(t, `module top #(parameter MODE = 1, parameter W = 8);
  if (MODE == 0) begin : zero leaf a(); end
  else if (MODE == 1) begin : one leaf b(); end
  else begin : other leaf c(); end

  if (W > 4) leaf wide(); else leaf narrow();

  case (MODE)
    0: leaf z0();
    1, 2: begin : cs leaf z12(); end
    default: leaf zd();
  endcase

  generate
    if (W == 8) begin leaf unnamed1(); end
    if (W == 9) begin leaf never(); end
    if (W == 8) begin leaf unnamed2(); end
  endgenerate
endmodule
module leaf; endmodule`, Options{})
	want := `top : top
  one
    b : leaf
  genblk2
    wide : leaf
  cs
    z12 : leaf
  genblk4
    unnamed1 : leaf
  genblk6
    unnamed2 : leaf
`
	if got := tree(d); got != want {
		t.Errorf("tree:\n%s\nwant:\n%s", got, want)
	}
	// Changing the parameter changes the structure.
	d2 := mustElab(t, strings.ReplaceAll(`module top #(parameter MODE = 7);
  if (MODE == 0) begin : zero leaf a(); end
  else if (MODE == 1) begin : one leaf b(); end
  else begin : other leaf c(); end
  case (MODE) 0: leaf z0(); default: leaf zd(); endcase
endmodule
module leaf; endmodule`, "MODE = 7", "MODE = 7"), Options{})
	if got := tree(d2); !strings.Contains(got, "other\n    c : leaf") || !strings.Contains(got, "genblk2\n    zd : leaf") {
		t.Errorf("tree:\n%s", got)
	}
}

func TestGenerateFor(t *testing.T) {
	d := mustElab(t, `module top #(parameter N = 3);
  genvar i;
  for (i = 0; i < N; i++) begin : g
    leaf #(.ID(i)) u();
    localparam SQ = i * i;
  end
  for (genvar j = N; j > 0; j -= 2) begin
    leaf #(.ID(j * 10)) v();
  end
  for (genvar a = 0; a < 2; a++) begin : outer
    for (genvar b = 0; b < 2; b++) begin : inner
      leaf #(.ID(a * 2 + b)) w();
    end
  end
  for (i = 8; i > 0; i = i / 2) begin : half
    leaf z();
  end
endmodule
module leaf #(parameter ID = 0); endmodule`, Options{})
	want := `top : top
  g[0]
    u : leaf
  g[1]
    u : leaf
  g[2]
    u : leaf
  genblk2[3]
    v : leaf
  genblk2[1]
    v : leaf
  outer[0]
    inner[0]
      w : leaf
    inner[1]
      w : leaf
  outer[1]
    inner[0]
      w : leaf
    inner[1]
      w : leaf
  half[8]
    z : leaf
  half[4]
    z : leaf
  half[2]
    z : leaf
  half[1]
    z : leaf
`
	if got := tree(d); got != want {
		t.Errorf("tree:\n%s\nwant:\n%s", got, want)
	}
	for path, want := range map[string]string{
		"top.g[2].u": "32'sh00000002", "top.genblk2[3].v": "32'sh0000001e", "top.genblk2[1].v": "32'sh0000000a",
		"top.outer[1].inner[0].w": "32'sh00000002", "top.outer[1].inner[1].w": "32'sh00000003",
	} {
		if got := paramStr(d.Find(path), "ID"); got != want {
			t.Errorf("%s.ID = %s, want %s", path, got, want)
		}
	}
	// A block's own localparam depends on its genvar.
	if got := paramStr(d.Find("top.g[2]"), "SQ"); got != "32'sh00000004" {
		t.Errorf("SQ = %s", got)
	}
	if n := d.Find("top.g[2]"); n.Kind != KindBlock || !n.HasIndex || n.Index != 2 || n.Def != nil {
		t.Errorf("block node: %+v", n)
	}
	// The loop count follows the parameter.
	d2 := mustElab(t, strings.Replace(`module top #(parameter N = 3); genvar i; for (i = 0; i < N; i++) begin : g leaf u(); end endmodule module leaf; endmodule`, "N = 3", "N = 3", 1), Options{})
	if len(d2.Tops[0].Children) != 3 {
		t.Error("loop count")
	}
}

func TestElaborationErrors(t *testing.T) {
	cases := []struct {
		name, src string
		opts      Options
		want      []string
	}{
		{"unknown module", "module top; nosuch u(); endmodule", Options{}, []string{diag.CodeUnknownModule}},
		{"unknown parameter", "module top; leaf #(.NOPE(1)) u(); endmodule module leaf #(parameter W=1); endmodule", Options{}, []string{diag.CodeUnknownParameter}},
		{"too many positional", "module top; leaf #(1, 2) u(); endmodule module leaf #(parameter W=1); endmodule", Options{}, []string{diag.CodeTooManyParameters}},
		{"local override", "module top; leaf #(.L(1)) u(); endmodule module leaf; localparam L = 0; endmodule", Options{}, []string{diag.CodeLocalParameterOverride}},
		{"body param hidden by an empty port list", "module top; leaf #(.B(1)) u(); endmodule module leaf #(); parameter B = 0; endmodule", Options{}, []string{diag.CodeLocalParameterOverride}},
		{"body param of a module without a port list", "module top; leaf #(.B(1)) u(); endmodule module leaf; parameter B = 0; endmodule", Options{}, nil},
		{"body param hidden by port list", "module top; leaf #(.B(1)) u(); endmodule module leaf #(parameter A = 0); parameter B = 0; endmodule", Options{}, []string{diag.CodeLocalParameterOverride}},
		{"direct recursion", "module top; top t(); endmodule", Options{Tops: []string{"top"}}, []string{diag.CodeRecursiveInstantiation}},
		{"mutual recursion", "module a; b u(); endmodule module b; a v(); endmodule", Options{Tops: []string{"a"}}, []string{diag.CodeRecursiveInstantiation}},
		{"parametrised recursion ends", `module top; rec #(.N(3)) r(); endmodule
module rec #(parameter N = 1); if (N > 0) begin : more rec #(.N(N - 1)) next(); end endmodule`, Options{}, nil},
		{"unbounded recursion", "module top; rec #(1) r(); endmodule module rec #(parameter N = 0); rec #(N + 1) next(); endmodule", Options{MaxDepth: 10}, []string{diag.CodeInstantiationDepth}},
		{"instance limit", "module top; leaf a[100] (); endmodule module leaf; endmodule", Options{MaxInstances: 50}, []string{diag.CodeInstanceLimit}},
		{"generate limit", "module top; genvar i; for (i = 0; i >= 0; i++) begin leaf u(); end endmodule module leaf; endmodule", Options{MaxGenerateIters: 20}, []string{diag.CodeGenerateLimit}},
		{"unknown top", "module top; endmodule", Options{Tops: []string{"nothing"}}, []string{diag.CodeUnknownTop}},
		{"no top", "module a; b u(); endmodule module b; a v(); endmodule", Options{}, []string{diag.CodeNoTop}},
		{"no default is not a top", "module lib #(parameter int W); logic [W-1:0] x; endmodule module top; endmodule", Options{}, nil},
		{"no default type parameter is not a top", "module lib #(parameter type T); T v; endmodule module top; endmodule", Options{}, nil},
		{"later parameter without default", "module lib #(int A = 1, B); logic [A+B:0] x; endmodule module top; endmodule", Options{}, nil},
		{"interface without a default is not a top", "interface i #(parameter int W); logic [W-1:0] x; endinterface module top; endmodule", Options{}, nil},
		{"element needing an override is still checked", "module lib #(parameter int W); localparam int L = W; int j = 1; if (j != 10) begin : blk end endmodule module top; endmodule", Options{}, []string{diag.CodeNotConstant}},
		{"no value is not blamed when unrooted", "module lib #(parameter int W); localparam int L = W + 1; logic [W-1:0] x; int y = L; endmodule module top; endmodule", Options{}, nil},
		{"instances of an unrooted element are not elaborated", "module lib #(parameter int W); nosuch u (); other #(.A(1)) v (); endmodule module other #(parameter int A); endmodule module top; endmodule", Options{}, nil},
		{"missing override reported at the instance", "module lib #(parameter int W); endmodule module top; lib u (); endmodule", Options{}, []string{diag.CodeNotConstant}},
		{"missing type override reported at the instance", "module lib #(parameter type T); T v; endmodule module top; lib u (); endmodule", Options{}, []string{diag.CodeNotConstant}},
		{"only elements needing an override", "module lib #(parameter int W); endmodule", Options{}, []string{diag.CodeNoTop}},
		{"named top with no default", "module lib #(parameter int W); logic [W-1:0] x; endmodule", Options{Tops: []string{"lib"}}, []string{diag.CodeNotConstant}},
		{"instantiated with an override", "module lib #(parameter int W); logic [W-1:0] x; endmodule module top; lib #(4) u(); endmodule", Options{}, nil},
		{"instantiated without an override", "module lib #(parameter int W); logic [W-1:0] x; endmodule module top; lib u(); endmodule", Options{}, []string{diag.CodeNotConstant}},
		{"defaults make a top", "module lib #(parameter int W = 2); logic [W-1:0] x; endmodule", Options{}, nil},
		{"non-constant condition", "module top; logic v; if (v) begin leaf u(); end endmodule module leaf; endmodule", Options{}, []string{diag.CodeNotConstant}},
		{"bad override value", "module top; leaf #(.W(nosuch)) u(); endmodule module leaf #(parameter W = 1); endmodule", Options{}, []string{diag.CodeUndeclared}},
		{"genvar misuse", "module top; int i; for (i = 0; i < 2; i++) begin leaf u(); end endmodule module leaf; endmodule", Options{}, []string{diag.CodeUndeclared}},
	}
	for _, c := range cases {
		_, ds := elaborate(t, c.src, c.opts)
		var got []string
		for _, d := range ds {
			got = append(got, d.Code)
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%s: got %v, want %v\n%v", c.name, got, c.want, ds)
		}
	}
}

func TestTypeParameters(t *testing.T) {
	d := mustElab(t, `typedef int word_t;
module top; leaf #(.T(word_t), .U(logic [7:0])) a(); leaf b(); endmodule
module leaf #(parameter type T = byte, parameter type U = bit); endmodule`, Options{})
	if got := paramStr(d.Find("top.a"), "T"); got != "word_t" {
		t.Errorf("a.T = %s", got)
	}
	if got := paramStr(d.Find("top.a"), "U"); got != "logic [7:0]" {
		t.Errorf("a.U = %s", got)
	}
	if got := paramStr(d.Find("top.b"), "T"); got != "byte" {
		t.Errorf("b.T = %s", got)
	}
	if p, _ := d.Find("top.a").Param("T"); !p.IsType || !p.Overridden {
		t.Errorf("T: %+v", p)
	}
}

func TestCancellation(t *testing.T) {
	c := compile(t, map[string]string{"t.sv": "module top; genvar i; for (i = 0; i < 100000; i++) begin leaf u(); end endmodule module leaf; endmodule"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d, _ := Elaborate(ctx, c, Options{})
	if d.Count > 5 {
		t.Errorf("a cancelled elaboration kept going: %d nodes", d.Count)
	}
	if ctx.Err() == nil {
		t.Error("ctx should report cancellation")
	}
	// A nil context is tolerated.
	if d, _ := Elaborate(nil, compile(t, map[string]string{"t.sv": "module top; endmodule"}), Options{}); len(d.Tops) != 1 {
		t.Error("nil context")
	}
}

func TestSignatureAndPaths(t *testing.T) {
	d := mustElab(t, `module top; genvar i; for (i = 0; i < 2; i++) begin : g leaf u[2] (); end endmodule module leaf; endmodule`, Options{})
	if d.Find("top.g[1].u[0]").Path() != "top.g[1].u[0]" {
		t.Error("path with indices")
	}
	var nilNode *Node
	if nilNode.Path() != "" {
		t.Error("nil path")
	}
	if got := splitPath("a[1].b[2][3].c"); strings.Join(got, "|") != "a[1]|b[2][3]|c" {
		t.Errorf("splitPath = %v", got)
	}
	_ = ast.Position{}
}

// Elaborate each vendored file as its own design: nothing may panic or run
// away, and the many small designs there elaborate cleanly.
func TestCorpusElaborates(t *testing.T) {
	total, nodes, withErrors := 0, 0, 0
	codes := map[string]int{}
	if _, err := os.Stat("../compliance"); err != nil {
		t.Skip("the compliance suites are not part of the released module")
	}
	err := filepath.WalkDir("../compliance/suites/sv-tests", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		toks, _ := preprocessor.Preprocess(path, string(data), nil)
		f, _ := parser.Parse(path, toks)
		c := sema.NewCompilation(sema.Options{})
		c.AddFile(f)
		des, ds := Elaborate(context.Background(), c, Options{MaxInstances: 10000, MaxSteps: 100000})
		total++
		nodes += des.Count
		if len(ds) > 0 {
			withErrors++
		}
		for _, d := range ds {
			codes[d.Code]++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d files, %d nodes, %d with diagnostics: %v", total, nodes, withErrors, codes)
	if total < 900 || nodes < 500 {
		t.Fatalf("too little elaborated: %d files, %d nodes", total, nodes)
	}
}

func FuzzElaborate(f *testing.F) {
	// Loops over variables declared outside them, which have no scope of their own (LRM 12.7.1),
	// around, in and between loops that do, in every kind of procedure and in a function.
	f.Add("module m(input logic c, d); logic [3:0] w [4]; logic [3:0] v; integer j, n; always_ff @(posedge c) for (j = 0; j < 4; j = j + 1) for (int i = 0; i < 4; i++) w[i][i] <= d; always_ff @(posedge c) w[1][3] <= d; endmodule")
	f.Add("module m(input logic c, d); logic [3:0] w [4]; logic [3:0] v; integer j, n; always_comb for (int i = 0; i < 4; i++) for (j = 0; i < 2; j = j + 1) for (int k = 0; k < i; k++) begin if (k == n) break; v[k] = d; end always_latch foreach (w[a]) for (n = a; n < 4; n = n + 1) begin if (a == 2) continue; w[a][a] = d; end assign v[2] = d, w[1][3] = d; endmodule")
	f.Add("module m(input logic c, d); logic [3:0] w [4]; logic [3:0] v; integer j, n; function void f(); for (;;) for (int i = 0, k = 3; i < k; i++, k--) begin w[i][k] = d; if (i == j) return; end endfunction initial for (j = 0; j < 2; j++) f(); final begin : b for (n = 0; n < 2; n++) repeat (2) for (int i = 0; i < n; i++) begin w[i][i] = d; disable b; end end always @(posedge c) while (j < 3) for (j = 0; ; j++) for (int i = 3; i >= 0; i--) if (i != j) w[i][i] = d; assign w[1][3] = d; endmodule")
	// Procedures where none may be (LRM 3.12.1): in no design element, in a package, and after
	// a word that is not yet "module".
	f.Add("logic v; assign v = 1; initial begin disable foo; v = 0; end function void f(); disable f; return; v = 0; endfunction always_comb begin f(); break; end")
	f.Add("package p; logic v; logic [3:0] w [4]; integer j; assign v = 1, w[1][3] = 1; initial begin : b forever begin #1; disable b; end v = 0; end always @(v) begin disable p.b; for (j = 0; j < 3; j++) for (int i = 0; i < 3; i++) begin if (i == 1) continue; w[i][i] = 0; end end endpackage")
	f.Add("modul m; logic v; assign v = 1; initial begin fork begin : b #1; end begin disable b; return; end join v = 0; end always_ff @(posedge v) begin : k if (v) disable k; v <= f(); end function f(); f = v; endfunction endmodule")
	// A constant that no instance overrides, in what a generate construct asks for (LRM 27.5).
	f.Add("package g; localparam bit EN = 0; endpackage module top(input logic x); logic v; always_comb if (g::EN) v = x; if (!g::EN) assign v = 0; case (g::EN) 1: assign v = 1; endcase for (genvar i = g::EN; i < 1; i++) if (1) initial v = i; endmodule")
	// Sizes that parameters decide, judged where they are written and in each
	// instance and specialization (LRM 10.9, 7.3.1, 23.10).
	f.Add("package p; class K #(int V = 2); localparam int W = V; endclass endpackage module s #(int N = 2, type T = logic [N-1:0]) (input union packed {T a; logic [2:0] b;} q); localparam int L = p::K#(N)::W + $bits(T); localparam logic [N-1:0] C = '1; typedef enum logic [N:0] {A = N, B = '1} t; int e [N] = '{1, C, A, $size(e), $bits(q.a)}; logic [N-1:0][1:0] v = '{N{'1}}; struct {int a; T b [L];} r [2] = '{'{1, '{N{f(C)}}}, '{T: 1, int: 2, default: '{0: 1, N: 2, 1: 3}}}; function automatic T f(ref T x); T k [N-1] = '{default: v}; k = {x, C}; return k.sum() + {N{C}}; endfunction wire [N:1] g, h; wire [3:0] i; alias g = h = i; and a [N:1] (g, h, i); class c #(int M = N); int z [M-3] = '{M{1}}; randc T y; function void m(); v = {<<(M-3){z, v}}; endfunction endclass c #(5) o; if (N > 2) begin : b initial if (N == 3) e = '{1, 2}; else v = {>>{e}}; end assert property (@(posedge v) i ##[N:2] i [*N:3] |-> $past(i, N-2)); module n; int e [N] = '{1, 2}; endmodule n u(); endmodule module m; s u(.q()); s #(3) w(.q()); s #(.N(3), .T(int)) x(.q()); endmodule")
	// The common type of a case, and of each comparison of "inside" (LRM 12.5, 11.4.13).
	f.Add("module m #(int n = 5); function automatic int f(logic [3:0] a); int q[$]; q.push_back(a); case (q.pop_front() + a) 5'd16, nosuch: return 1; 1.5: return 2; \"ab\": return 3; endcase case (~a) inside [a+4'h1:'1], 40'bx, $: return 4; [1 +/- 2]: return 5; endcase casez (-a) {200000{8'h41}}: return 6; n'(a): return 7; default return 8; endcase endfunction localparam int V = f(15); case (4'hf + 4'h1) n: ; 5'd16: s u(); (n-5)'(1): ; default: ; endcase localparam bit B = ((1'bx ? 4'hf : 4'h7) + 4'h1) inside {5'd16, 4'sh8, [$:n], 1.5}; endmodule")
	// Enums whose values are made of earlier members.
	f.Add("module m #(int n = 5); typedef enum {A = n, B = A * 2, C = f(B), D = B | C, E} t; function automatic int f(int i); t v = B; return v + i; endfunction t x; localparam t k = E; int w[$]; initial w = w.find with (item > $bits(enum {item = A, F = item * 3})); let l(int a) = $bits(enum {a = 2, G = a + E}); if (k == 3) begin : g enum logic [k:0] {H = ~A, I = f(I)} y; end class c #(int n = 1); extern function int g(); extern constraint z; rand int r; endclass function int c::g(); enum {J = n, K = J * 3} v; return K; endfunction constraint c::z { r > $bits(enum {L = n, M = 1}); } c #(2) o; endmodule")
	// Enums whose values read names of what is around them.
	f.Add("module m; localparam int A = 3; int w[$]; if (1) begin : g typedef enum {A = A + 1, B = A} t; end initial w = w.find with (item > w.sum(k) with (k + item.index + $bits(enum {C = $bits(item), D = D}))); let f(a, byte b) = $bits(enum {E = $bits(a), F = $bits(b)}); class c #(int n = 1, type T = enum {G = n, H = 1}); rand int x; constraint l { foreach (w[i]) x > $bits(enum {I = $bits(i)}); } endclass c #(2, int) o; initial randsequence (s) s : t(1); t(int p) : { int q; q = $bits(enum {J = $bits(p), K = $bits(q)}); }; endsequence endmodule")
	// Enums whose values and bases each instance and specialization decides.
	f.Add("module s #(int n = 5, enum logic [n:0] {A = n, B = 1} p = B, type T = C#(enum {D = n, E = 1})) (input enum {F = n, G = 1} q); typedef enum logic [1:0] {H = n, I = 1} t [2]; t v; localparam int k = I + D; if (n > 1) begin : g typedef enum {J = n, K = 1} u; end checker c; enum {L = n, M = 1} w; endchecker endmodule class C #(type T = enum {A, B}, int n = 1, enum {D = n, E} k = type(k)'(n), type U = enum {P = n, Q = 1}); T x; localparam int i = U'(k); endclass module m; s #(1) a(.q()); s #(.n(2), .T(int)) b(.q()); C#(.n(1), .U(int)) c; int i = C#(.n(1), .U(int))::Q; for (genvar g = 0; g < 2; g++) begin : l typedef enum {A = g, B = 1} t; end endmodule")
	// Enums written in headers, whose names the scope around them has (LRM 6.19).
	f.Add("module s #(int W = 4, type T = enum logic [W-1:0] {A = W, B}, enum {C, D = B} p = D) (input enum {E = 2 * W, F} q, input struct packed {enum logic {G, H} e;} r); localparam type U = enum {I = F}; for (genvar i = 0; i < $bits(enum {J = i, K}); i += 32) begin : g localparam int x = J + W; end function automatic enum {L = W} f(enum {M, N} a = N); for (enum {O, P} v = O; v != P; v = P) begin int k = $bits(enum {Q = $bits(v)}) + Q; end return L; endfunction localparam int y = f() + B + F + I; endmodule class c #(type T = enum {A, B}, int n = B); rand T x; constraint k { x < $bits(enum {C = $bits(x)}) + C; } endclass module m; s u(.q(), .r()); s #(1, int) v(.q(), .r()); c #(byte) h; endmodule")
	// Enums of bases of more than one word, counted over its end (LRM 6.19).
	f.Add("module m #(int n = 5); enum longint {A = '1, B, C = 0} a; enum logic [64+n:0] {D[3] = '1, E, F = 'x, G = 'x, H} b; enum bit signed [199:0] {I = 1 << 64 - 1, J[2], K = -1, L = '1} c; enum {Y0 = Y1, Y1 = 3, Y2 = Y0} d; endmodule")
	// Strings longer than a vector (LRM 6.16), made and read in every way.
	f.Add("class C #(string s = \"\"); localparam int L = s.len(); endclass module s #(string p = \"\", parameter q = 1); if (p.len() == q) $error(\"%s\", p); endmodule module m; function automatic string g(int n); string t = \"a\", a[$]; int k[string]; repeat (n) t = {t, t}; a.push_back(t); k[t] = 1; t.putc(3, \"b\"); return {t.toupper(), $sformatf(\"%s%0d\", a[0], k[t])}; endfunction localparam string S = {32768{\"abcdefgh\"}}, T = g(18), U = {{0{S}}, S, T, 8'h41}; localparam P = {40000{\"abcd\"}}; localparam int V = P, W = P == S; localparam string A[2] = '{S, P}; s #(U, C#(S)::L) u(); s #(A[1]) v(); if (S < T && S.substr(1, 200000) != \"x\") logic [7:0] w = P; endmodule")
	f.Add("module m; function automatic int f(); string s = \"ab\"; string q[$]; forever begin s = {s, s}; q.push_back({2000000000{s}}); s = $sformatf(\"%s%h\", s, s); end return 1; endfunction localparam int X = f(); localparam string S = {2000000000{\"abcdefgh\"}}; localparam string A = {S, S}, B = {A, A}; localparam int n = 3; logic [{n{S}}.len():0] v; endmodule")
	// Parameter lists that make no specialization, before every kind of member,
	// and enums judged for specializations that are only named (LRM 8.25, 6.19).
	f.Add("class C #(int p = 1, type T = int); typedef enum {A = p, B = 1} e; localparam int q = p; class I; T x; endclass static function int f(); return p; endfunction endclass class D #(int p); typedef C#(p)::e e; localparam int q = C#(p, C#(p))::q; endclass module s #(int w = 1); class K #(int i = C#(1, 2)::q); logic [w:0] v; endclass K#(1) k; localparam int a = D#()::q + C#(.p(1), .p(2))::q + C#(.q(1))::f() + C#(int, 5)::A + C#($time)::B; if (C#(w)::q == D#(w)::q) begin : g C#(w)::I i; D::e x; end endmodule module m; s #(2) a(); s #(3) b(); initial a.k = b.k; endmodule")
	// Members of a class that lead back to themselves through a specialization
	// of it (LRM 6.18, 8.25), in instances with parameters of their own.
	f.Add("package p; class C #(int W = 1, type V = virtual bus#(W+1)); V v; virtual bus w; typedef enum {A = W, B = 2} e; e x; localparam int L = $bits(v.d) + $bits(w.d); class I; localparam int S = $bits(v.d); endclass endclass endpackage interface bus #(int W = 8); logic [p::C#(W)::L-1:0] d; logic [W-1:0] s; endinterface module m; p::C#(4, virtual bus#(4)) a; p::C#(4, virtual bus#(5)) b; localparam int X = p::C#(3)::L + p::C#(2)::I::S; if (X == 3) logic z; endmodule")
	f.Add("package p; class A #(int n = 1, type T = logic [n:0]); localparam int V = n + $bits(T); typedef enum int {E = V} e; T v; class In #(int k = n); localparam int I = V + k; endclass static function T g(T a); return a; endfunction static function int r(int k); return k <= 0 ? n : A#(n+1)::r(k-1); endfunction endclass endpackage module s #(int P = 1); class B #(int n = P) extends p::A#(n + P); static p::A#(n) h; typedef p::A#(n, B#(n+1)) H; localparam int U = p::A#(n)::In#(P)::I + $bits(h.v) + H::E + V + p::A#(n)::r(3); function void f(); h = this; v = h.g(v); endfunction endclass B#(2) b; for (genvar i = 0; i < 2; i++) begin : g class C #(int j = i); localparam int V = B#(i+j)::U; endclass logic [C#(3)::V:0] x; end endmodule module m; s #(3) a(); s c(); endmodule")
	f.Add("typedef class C; interface lb #(int W = 9, type T = int); C#(W) h; C#(W, 0) g; logic [$bits(h.m):0] q; logic [$bits(g.m):0] r; virtual lb#(W, C#(W)::A) n; modport mp(input .p(q), .o(n.r)); endinterface class C #(int W = 1, int K = 3); virtual lb#(W+1).mp v; static virtual lb#(W) s; logic [((W > K) ? 1 : $bits(v.p)):0] m; typedef logic [$bits(s.o):0] A; localparam int L = $bits(s.q); static function logic [$bits(v.q):0] f(logic [C#(W+1)::f(0):0] a); return a; endfunction endclass module top; C#(3) x; virtual lb#(2) y; lb#(3) i(); logic [$bits(x.m) + $bits(y.o) + $bits(top.z):0] z; if (C#(3)::L == 4) logic w; endmodule")
	f.Add("module top; sub s(); logic [$bits(s.r):0] q; class C #(int W = 1); typedef logic [$bits(top.q):0] A; static logic [$bits(top.s.r) + $size(C#(W+1)::x):0] x; endclass C#(1)::A a; for (genvar i = 0; i < 2; i++) begin : g logic [$bits(top.g[i].v):0] v; end endmodule module sub; logic [$bits(top.q) + $bits(top.a):0] r; endmodule")
	f.Add("module n #(int P = 1); class C #(int i = P); typedef C#(i+P)::A A; endclass C#(P)::A x; class D; localparam int V = E#(1)::V; endclass class E #(int i = 0); localparam int V = D::V; endclass logic [E#(P)::V:0] y; endmodule module m; n #(2) u(); n #(3) v(); endmodule")
	f.Add("interface f #(int i = 0); class C #(int j = 0, int k = $bits(C#(j+1)::A)); typedef logic [k:0] A; endclass typedef C#(i)::A T; endinterface module s(f p); typedef p.T T; T x; endmodule module m; f #(3) u(); s v(u); for (genvar g = 0; g < 2; g++) begin : b class C #(int i = g); typedef C#(i+1)::A A [$]; endclass C#(g)::A x; end endmodule")
	f.Add("module n #(int P = 1, type T = int); class C #(int i = P); static function int f(); if (i == 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; C#(i-1) h; A v; endclass C#(P) x; T y; if ($bits(x.v) != P + 1) $error(\"w\"); endmodule module m; class D #(type U = byte); static U u; typedef logic [$bits(u):0] A; endclass n #(2, D#(D#(int)::A)::A) u(); n #(-1) v(); endmodule")
	// Indexed calls with the iterator in their arguments (LRM 7.12, 13.5).
	f.Add("module sub; function int f(int a); return a; endfunction endmodule module sub2; int f; endmodule module m; sub u[2](); sub2 w[2](); typedef struct { int v; } s_t; s_t q[$], qq[$]; int r; initial begin r = q.sum() with (u[1].f(item.v) + w[0].f(item.v)); qq = q.find(x) with (u[1].f(x.v) > 0); r = q.sum(w) with (w[1].f(1)); end endmodule")
	// Indexed calls in unrestricted and restricted object constraints (LRM 18.7).
	f.Add("class D; function int v(int a); return a; endfunction endclass class C; rand int x; D g[2]; endclass module leaf; int v; endmodule module m; leaf g[2](); C h = new; initial begin void'(h.randomize() with { x < g[1].v(1); }); void'(h.randomize() with (x, g) { x < g[1].v(2); }); void'(h.randomize() with ((g)) { x < g[0].v(3); }); end endmodule")
	// Indexed calls of a value inside with clauses, nested ones, an inside set,
	// a covergroup bin and randomize constraints (LRM 13.5, 7.12, 18.7).
	f.Add("class C; rand int a; endclass module m; for (genvar i = 0; i < 2; i++) begin : g int v; end int q[$], x; logic clk; C h = new; covergroup cg @(posedge clk); coverpoint x { bins b[] = {[0:3]} with (item > g[1].v(1)); } endgroup cg c = new; initial begin x = q.sum() with (item + g[1].v(1)); x = q.sum() with (q.sum() with (g[0].v(2))); void'(q.find(k) with (k inside {g[1].v(4)})); void'(h.randomize() with (a) { a == g[0].v(5); }); void'(q.find(g) with (g[1] > 0)); x = q.sum() with (g[ end endmodule module top; m a(); m b(); endmodule")
	// A callee above a value of its name in a package (LRM 26.2), and local
	// formals that follow one with unpacked dimensions (LRM 16.8.2).
	f.Add("function int f(int a); return a; endfunction package p; function int g(); return f(1); endfunction int f; endpackage module m(output int o); int x; initial x = p::g() + f(2); int f; assign o = f; logic clk; sequence s(local input int a, b [2], c, d [1:0] = '{0, 0}); (1, c = a) ##1 c(1) ##1 b(1) ##1 d(1); endsequence assert property (@(posedge clk) s(x, '{x, x}, x)); endmodule")
	// Calls above a value of the same name declared below (LRM 6.5, 23.8.1),
	// and calls of a sequence's local variables and formals (LRM 16.8.2, 16.10).
	f.Add("function int f(int a); return a; endfunction module m; int x; initial x = f(1, 2); int f; if (1) begin : g initial x = f(1); int f; end logic clk; sequence s(local input int a, b, c); int y; (1, y = a) ##1 y(1) ##1 a(1) ##1 c(1); endsequence sequence t(u); u(1); endsequence assert property (@(posedge clk) s(x, x, x)); endmodule")
	// Base classes and interface classes that lead back to themselves through
	// typedefs, scoped names and nested classes (LRM 8.13, 8.26).
	f.Add("package p;typedef A T class A extends T::B class B extends a")
	f.Add("package p typedef A::B T class A extends T ... class B extends C")
	f.Add("typedef class B; class A extends B; int x; endclass class B extends A; endclass class C; endclass module m; A a; C c; C r; initial begin r = 1 ? a : c; a.x = 1; end endmodule")
	f.Add("typedef interface class B; interface class A extends B, B; endclass interface class B extends A, A; endclass class C implements A, B; endclass module m; C c; endmodule")
	// A class that is its own base through a typedef or a qualified name (LRM 8.13).
	f.Add("package p; typedef class A; typedef A T; class A extends T; int x; function new(); super.new(); x = super.x; endfunction endclass typedef class B; class C extends p::B; endclass class B extends C; endclass endpackage module m; p::A a = new; initial a.x = 1; endmodule")
	// Calls of values rather than tasks or functions (LRM 13.5), through every
	// kind of name, and one left unfinished.
	f.Add("package p; int pv; endpackage class C; int cv; static int sv; endclass interface ifc; int n; endinterface module o(ifc i); int v; initial i.n(1); endmodule module top; int v; ifc u(); o a(u); o r[2](u); for (genvar k = 0; k < 2; k++) begin : g int gv; end C h = new; struct { int f; } s; initial begin v(1); a.v(1); r[1].v(1); g[0].gv(1); p::pv(1); C::sv(1); h.cv(1); s.f(1); v = v(2) + r[0].v(3); v( end endmodule")
	f.Add("interface bus #(parameter int N=1); logic [N-1:0] v; typedef logic [N-1:0] t; endinterface module c (bus p, bus a [1:0]); localparam W=$bits(p.v)+$bits(a[0].v); typedef p.t u; endmodule module top; bus #(3) x(); bus y [1:0] (); c u (x, y); localparam H=$bits(x.v); endmodule")
	f.Add("interface i; i h(); localparam W=$bits(h.v); logic v; endinterface module top; i x(); endmodule")
	// Interfaces never made, whose environments the look-ahead works out and freeze completes.
	f.Add("interface bus #(parameter int W = 8); logic [7:0] d [W]; endinterface interface outer #(parameter int W = 8); bus #(W) in (); endinterface module rc (bus p); logic [7:0] v [3]; assign v = p.d; rc r (.p(p)); endmodule module top; logic q; bus #(4) b [q] (); outer #(5) o [q] (); bus s (); rc u (.p(s)); logic [7:0] x [2], y [2]; assign x = b.d; assign y = o.in.d; localparam int P = $bits(o.in.d); endmodule")
	f.Add("module top; bus #($bits(h.v)) h(); c u (.p(h), .*); endmodule module c (interface.mo p); typedef p.t u; endmodule interface bus #(parameter N=1); logic [N-1:0] v; endinterface")
	// Type names written above a typedef of the same name, which name the type
	// of an enclosing scope, a wildcard import or nothing yet (LRM 26.3, 6.18,
	// 8.24), and the qualified forms that name no local typedef.
	f.Add("typedef int a_t; class K; typedef a_t a_t [$bits(a_t)]; typedef a_t b_t; typedef b_t a_t; a_t x; endclass module m; typedef a_t; typedef a_t a_t; if (1) begin : g localparam type T = a_t; typedef T a_t [2]; end K k; endmodule")
	f.Add("package q; typedef int c_t; endpackage package p; import q::*; localparam type T = c_t; typedef byte c_t; typedef struct { c_t f; } c_t; endpackage typedef int T; class C; extern function void f(T x); typedef real T; endclass function void C::f(T x); endfunction module m #(parameter type P = c_t); import p::*; typedef $unit::T T; typedef q::c_t c_t; c_t y; endmodule")
	f.Add("package p; typedef shortint a_t; int v_t; endpackage int a_t; parameter b_t = 3; module m; a_t z; b_t y; import p::*; localparam int W = $bits(a_t); v_t w; typedef byte a_t; typedef byte b_t; endmodule typedef int T; class C; extern function void f(T x); typedef real T; endclass function void C::f(C::T x); endfunction")
	f.Add("typedef int a_t; class B #(type T = shortint); typedef T a_t; endclass class D extends B; localparam int W = $bits(a_t); a_t v; class N; a_t n; endclass typedef byte a_t; endclass class K extends B#(byte); typedef a_t a_t; endclass interface class I; typedef int c_t; endclass interface class J extends I; typedef c_t c_t; endclass class P #(type Q = B) extends Q; c_t u; typedef int c_t; endclass module m; D d; K k; P#() p; endmodule")
	f.Add("typedef shortint a_t; typedef int C; parameter int v = 7; package p; typedef int a_t; parameter int v = 5; endpackage bind tgt chk #(.W($bits(a_t)), .T(a_t)) u(); module chk #(int W = 0, type T = logic); endmodule module tgt; localparam int X = $bits(a_t) + v + $bits(C); import p::*; localparam type a_t = byte; class C; endclass endmodule module top; tgt t(); endmodule")
	f.Add("class B; int k; endclass package p; class B; int k; endclass endpackage package q; import p::*; typedef class B; typedef interface class I; class A; B b; I i; function int f(); return b.j; endfunction endclass class B; int j; endclass interface class I; endclass endpackage module top; typedef class B; typedef struct s_t; typedef T; if (1) begin : g typedef class B; class A; B b; endclass class B; endclass end class B; endclass typedef struct packed { logic a; } s_t; localparam type T = int; q::A a = new; endmodule")
	f.Add("class C1; localparam int W = 1; typedef int T; endclass class C2; localparam int W = 2; typedef byte T; endclass class P #(int N = 0); localparam int W = N; endclass typedef C1 a_t; class C; localparam int W = 1; endclass class K; typedef a_t::T x_t; extern static function int f(); typedef C2 a_t; endclass function int K::f(); a_t::T v; return a_t::W; endfunction module top #(type Q = C1); localparam int W = a_t::W + C::W + $unit::a_t::W + P#(3)::W + Q::W; a_t::T v; typedef class a_t; class D extends a_t; endclass class a_t; localparam int W = 2; endclass class C; localparam int W = 2; endclass endmodule")
	f.Add("module top #(parameter N = 2); genvar i; for (i = 0; i < N; i++) begin : g leaf #(i) u(); end defparam g[0].u.W = 3; endmodule module leaf #(parameter W = 1); endmodule")
	f.Add("module a #(parameter N = 1); if (N < 4) a #(N + 1) next(); endmodule")
	// Modules nested in others, which read the values of the instance around them (LRM 23.4).
	f.Add("interface b #(int W = 1); logic [W-1:0] d; typedef logic [W-1:0] t; endinterface module o #(int N = 1, type T = logic, parameter U = N) (b p); localparam int L = N * 2; typedef logic [N-1:0] vec; enum {A = N, B} e; class C #(int Q = N); vec m; T t; endclass function int f(int x); return x + N; endfunction module i #(int P = N, Q = L) (input vec a); T t; C #(P) c; typedef p.t pt; enum bit [1:0] {G = N} g; module d; localparam int K = $bits(T) + $bits(c.m) + P + f(B) + $bits(U); if (K < 9) i #(K) r(); endmodule d u(); if (N > 1) o #(N - 1, T) r(p); endmodule i u(.a()); for (genvar g = 0; g < N; g++) begin : l module k; localparam int Z = g; endmodule k u(); i #(g) v(); end endmodule module top; b #(2) x(); o #(3, int) a(x); o c(x); defparam c.N = 2; defparam a.u.P = 5; bind i o #(N) z(p); endmodule")
	f.Add("module o #(int N, type T); module i #(T P = N, int M = o.N); localparam type S = T; S s; interface n #(int W = N); logic [W-1:0] d; endinterface n x(); module c (n y); localparam int K = $bits(y.d); endmodule c u(x); o #(M - 1, S) r(); endmodule i u(); i #(.M(u.M)) v(); endmodule module top; o #(4, int) a(); o #(nosuch) b(); o #(a.u.P) c(); endmodule")
	f.Add("module m; localparam type C = C; typedef struct packed { C q; } s_t; s_t s; localparam type A = B; localparam type B = A; wire A w; endmodule module t #(parameter type T = real); typedef enum T {X, Y} e_t; wire T [1:0] v; endmodule module top; t u (); t #(.T(bit)) v (); endmodule")
	f.Add("module m; localparam type S = struct packed { struct packed { S x; } y; }; wire S w; endmodule package p; localparam type S = struct packed { struct packed { S x; } y; }; endpackage module n; wire p::S w; endmodule")
	f.Add("class C #(type A = int, type B = A); typedef enum B {X, Y} e_t; e_t e; endclass module top; C #(real) c; C d; endmodule")
	f.Add("interface i; modport m(); endinterface module top; i b(); c u(.x(b.m), .*, .y); wire w; assign q = w; endmodule module c(i x, input y); endmodule bind c chk k(.*);")
	f.Add("module c #(int V = 1); int x; module i; endmodule if (V == 2) begin : g i u(); end endmodule module o #(int N = 1) (,); module c(,.a()); endmodule module i #(int P = N); int x; module j; endmodule endmodule for (genvar k = 0; k < N; k++) if (k) i #(k) u(); else begin : h i v[2](); end endmodule module top; logic k; module i(input a); assign k = a; endmodule module n; assign k = 1; endmodule module c; initial n.x = 1; endmodule o #(3) q(); o r(); assign k = 0; endmodule bind o : top.q, top.r, r i #(2) b(); bind top.n c #(2) d(); bind i c e(); bind top : top, top.c c f(); bind c i z();")
	f.Add("module top; leaf u(1, 2, .p(3)); leaf v[2:0](.*); endmodule module leaf(input [3:0] p, q); endmodule bind top.u : x leaf z();")
	f.Add("module chk; endmodule module leaf; endmodule module h; module n; bind leaf chk c(); endmodule endmodule module o; module k; endmodule k z(); for (genvar g=0; g<2; g++) begin bind k chk c(); end endmodule module top; leaf l(); o a(), b(); extern module i #(parameter int P)(a,,b); module i(.*); input a, b; bind top.l h y(); endmodule endmodule bind top h x(); bind $root.top.l leaf w(); bind k : $root.top.a.z, top.b chk d(); bind h h q();")
	f.Add("interface m; checker k; endchecker endinterface module c; endmodule module top; m a[2](); module n; int x; endmodule module q; bind n c w(); endmodule initial top.n = 1; endmodule bind m c x(); bind m : top.a[0], a[1] k y(); bind top.a[1] c z(); bind n c v(); bind top.n k u();")
	f.Add("module top; leaf u[3:0] (); case (1) 1: leaf v(); default: ; endcase endmodule module leaf #(parameter type T = int); endmodule")
	f.Add("module top; wire a; cellx #(3, .W(4)) u [1:0] (a, , .q, .r(), .*); cellx v (.A(nope[0]), .B(ext)); endmodule bind cellx leaf l(); module leaf; endmodule")
	f.Add("module top; class b_c; int v = 1; function new(int k = 2); v = v + k; endfunction virtual function int f(); return v; endfunction endclass class d_c extends b_c; function new(); super.new(5); endfunction function int f(); return v * 2; endfunction endclass function automatic int g(); b_c h; d_c d = new; h = d; return h.f(); endfunction if (g() == 12) begin : ok end endmodule")
	f.Add("module top; typedef union tagged { void N; int V; } o_t; function automatic int f(o_t o); case (o) matches tagged V .x &&& x > 1: return x; tagged N: return 0; endcase if (o matches tagged V .y) return y; return -1; endfunction if (f(tagged V (2)) == 2) begin : g end endmodule")
	f.Add("module top; function automatic int f(); chandle h; chandle g = null; if (h == g && !h) return 1; return h != null; endfunction if (f() == 1) begin : g end endmodule")
	f.Add("module top; localparam int P [3] = '{3, 1, 2}; function automatic int f(); int q [$] = P; int r [$]; q.sort with (-item); r = q.find_index(x) with (x > 1); return q.sum() with (item * item.index) + r.size() + P.max()[0]; endfunction if (f() > 0) begin : g end endmodule")
	f.Add("module top; function automatic int f(); int q [$] = '{1, 2, 3}; int m [int]; int k; m[1] = 2; return (q.pop_front() + q.pop_back()) * (m.first(k) || q.pop_front()) + (0 && q.pop_front()); endfunction if (f() == 4) begin : g end endmodule")
	f.Add("module top; typedef union { int i; byte b; struct { int x; } s; } u_t; typedef struct { u_t u [2]; } w_t; function automatic int f(); w_t w; u_t v; w.u[1].i = 300; w.u[0].s.x = 2; v = w.u[1]; v.b = 1; return v.i + w.u[1].b + w.u[0].s.x; endfunction if (f() > 0) begin : g end endmodule")
	f.Add("module top; function automatic int f(); int m [string]; string k; int s = 0; m[\"b\"] = 2; m[\"a\"] = 1; m.delete(\"c\"); if (m.first(k)) do s = s * 10 + m[k]; while (m.next(k)); foreach (m[j]) s += m[j]; return s + m.num() + m.exists(\"a\"); endfunction if (f() > 0) begin : g end endmodule")
	f.Add("module top; function automatic int f(); int q [$]; int d []; int s = 0; for (int i = 0; i < 4; i++) q.push_back(i); d = new[3](q); q.insert(1, 7); q.delete(0); foreach (q[k]) s += q[k]; s += q.pop_front() + d.sum() + $size(d); return s; endfunction if (f() > 0) begin : g end endmodule")
	f.Add("module top; function automatic int f(); int a [64]; int b [64]; for (int i = 0; i < 64; i++) a[i] = i; b = a; a[0] = 9; b[1] = a[0]; return b[0] + b[1]; endfunction if (f() == 9) begin : g end endmodule")
	f.Add("package p; typedef struct { int a; int b; } e_t; typedef e_t l_t [3]; typedef struct { int n; l_t arr; } c_t; function automatic c_t mk(); c_t c = '{default: 0}; for (int i = 0; i < 3; i++) c.arr[i].a = i; c.n = c.arr[2].a; return c; endfunction localparam c_t C = mk(); endpackage module top; if (p::C.n == 2) begin : g end endmodule")
	// Class specializations with values given in the context of their
	// parameters' types, and types that name earlier parameters (LRM 8.25, 10.8).
	f.Add("class C #(int W = 4, bit [W-1:0] N = 0, parameter signed S = 0, type T = int, T V = 0); int k; T v; function void f(); k = v; endfunction endclass module top; C #(8, 8'hFF + 8'h01, 4'd5, byte, 300) a; C #(.N('1), .S('x)) b; initial b = a; endmodule")
	// Arrays at and over the limits of this tool (LRM 7.4.2): sizes, bounds,
	// nested dimensions and constants too large to evaluate.
	f.Add("module c #(parameter int N = 4) (input logic [7:0] i [N]); logic [7:0] a [N]; typedef logic [7:0] t [N]; t b; initial begin a[0] = 0; b[0] = 0; end endmodule module top; c #(1 << 25) u (.i()); c #(16777216) v (.i()); logic [7:0] m [2147483646:2147483647]; logic [1048576:0] w; localparam logic [7:0] P [4096][4096] = '{default: 8'h1}; localparam int B = $bits(m) + $bits(P); initial $display(m[2147483647], w, P[1][2], B); endmodule")
	// Tasks and functions called by a simple or dotted name found only above
	// the instance (LRM 23.8, 23.8.1), with wrong arguments and none found.
	f.Add("module leaf; int n; initial begin n = f(1, 2) + g(); poke(.v(n), .w(1)); o.put(); n = o.get(n); nope(); x.y(); end endmodule module other; function int get(); return 1; endfunction task put(input int v); endtask endmodule module top; function int f(int a); return a; endfunction task poke(input int v); endtask other o (); if (1) begin : b function int g(); return 0; endfunction leaf l (); end leaf m (); endmodule")
	// The same calls used as values, with arguments of the wrong type, from a
	// function, and of things that are not tasks or functions (LRM 13.3,
	// 13.4, 13.4.1, 13.5).
	f.Add("class C; endclass module other; int v; leaf l (); function void ovf(int a); endfunction endmodule module leaf; C h; int n; initial begin n = vf(1); n = t(1); n = f(h); n = o.ovf(1); o.v(1); o.l(2); void'(f(3)); end function automatic int g(); t(1); fork t(2); join_none return 0; endfunction endmodule module top; function automatic int f(int a); return a; endfunction function void vf(int a); endfunction task automatic t(input int a); endtask other o (); leaf m (); endmodule")
	// Interface instances connected to themselves, in every way a connection is
	// written, to each other, and in chains and graphs that end (LRM 23.3.3.4).
	f.Add("interface x #(int V = 1); function automatic void g(ref logic [V-1:0] v); endfunction endinterface module A #(int N = 2); typedef int t [N]; t a; x #(N) j(); function automatic void g(ref logic [N-1:0] v); endfunction class d #(int M = 1); d #(M+1) e; function void f(); logic [3:0] q; g(q); j.g(q); A.g(q); if (M) {>>{q}} = j; endfunction endclass d #(3) y; endmodule")
	f.Add("class c #(int N = 1); extern function void f(); function automatic void g(ref logic [N-1:0] x); endfunction endclass function void c::f(); int e [N]; e = '{1, 2}; {>>{e}} = N; endfunction interface i #(int N = 1); function automatic void f(ref logic [N-1:0] x); endfunction endinterface module A; logic [2:0] v; c #(2) h; i #(3) u[2](); initial begin h.g(v); c#(3)::g(v); u[1].f(v); if (0) {<<{v}} = h; end assign {>>{v}} = v; endmodule")
	f.Add("interface bus(bus s); endinterface module A; bus s(s); endmodule")
	f.Add("interface bus #(int W = p.W)(bus.mp p); logic [W-1:0] v; localparam int L = $bits(p.v); modport mp(input v); endinterface module A; bus a(.p(a.mp)), b[2](b[1]), c[2](c), d(d.p), e(f), f(e); if (1) begin : g bus p(.p); bus a(a); bus q(.*); end for (genvar i = 0; i < 2; i++) begin : h bus s(h[1-i].s); bus t(t); end defparam a.W = 3; endmodule bind A bus x(x);")
	f.Add("interface bus(interface p[2]); if (1) begin : g logic v; end endinterface interface one(interface p); one i(p); endinterface module B(interface q); one r(q); endmodule module A; bus s[3](s[0:1]); bus t(t); one u(u); one w(b.r); B b(w); B c(u); endmodule bind bus one x(x);")
	f.Add("interface leaf; logic v; endinterface interface hop(interface p); endinterface module sub(interface s, leaf r[2]); if (1) begin : g hop s(s); hop r[2](r); logic q; if (1) begin : q hop q(q); end end endmodule module top; leaf q(); wire w; if (1) begin : k hop w(w); hop q(q); end sub u(nothere, ); endmodule bind sub hop z(s);")
	f.Add("interface leaf #(int W = 2); logic [W-1:0] v; endinterface interface hop(interface p, interface q); logic v; if (1) begin : g assign v = p.v; end endinterface module B(interface q); logic [3:0] w; assign w = q.p.v; endmodule module top; leaf #(3) l(); hop a(l, l); hop b(a, a); hop c(b, a); hop d[2](c, b); hop e(d[0], d[1]); B u(e); B v(a); endmodule")
	f.Add("interface J #(int P = 2); logic [P-1:0] nq; endinterface interface I #(int N = 2) (input c); logic [N-1:0] q; J #(N) jj(); function automatic logic [N-1:0] f(int x[N]); return 0; endfunction clocking cb @(posedge c); input q; input k = {q, jj.nq}; input r = cb.r; endclocking modport m(input .z(q), .y({z, y}), clocking cb); endinterface module s #(int N = 1)(I.m p, interface g); logic [2:0] v; initial case (N) inside [$:1]: {>>{v}} = p.z; [2:$]: v = ({<<{g.cb.k}}); default: {>>{v}} = p.y; endcase endmodule module m; logic c; virtual I #(3).m h; I #(4) i[2](c); I j(c); s u(j, i[1]); s #(3) w(j, j); int a[2]; initial begin {>>{a}} = h.cb.k; {>>{a}} = $root.m.j.f(a); {>>{a}} = h.y; end endmodule")
	f.Add("interface ow #(int N = 2); class K; logic [N-1:0] q; function automatic void r(ref logic [N-1:0] x); endfunction endclass class S extends K; K in = new; endclass K k = new; S o = new; endinterface class ou; virtual ow #(3) i; logic [2:0] v; function void f(); {>>{v}} = i.o.in.q; i.k.r(v); v = {>>{ov.a.k.q}}; endfunction endclass module s #(int N = 1) (ow p); logic [2:0] v; initial begin p.k.r(v); {>>{v}} = p.o.q; end endmodule module ov; ov z(); ow #(3) a (); ow b (); s c (a); s #(2) d (b); ou h; logic [2:0] v; initial begin v = {>>{b.o.in.q}}; {>>{v}} = a.k.q; end endmodule")
	f.Add("interface tw #(int N = 2) (input clk); typedef enum logic [N:0] {A, B} e_t; typedef struct {int a; e_t m; e_t n [2];} s_t; e_t e, ar [2]; s_t s; function e_t f(); return A; endfunction clocking cb @(posedge clk); inout e, s; output x = ar; endclocking class K; e_t m; logic [$bits(e)-1:0] q; endclass K k = new; initial begin cb.e <= A; tw.e = cb.e; s = cb.s; end endinterface module tv #(int N = 1) (input clk); tw #(N) a (clk), b [2] (clk); class H; logic [$bits(a.e)-1:0] q; endclass H h = new; initial begin a.e = a.f(); a.s = '{1, a.e, '{a.A, a.k.m}}; b[0].e = b[1].e; b[0].cb.e <= b[0].ar[1]; a.ar = a.cb.x; end endmodule module tx; tx r (); tv t [tx.u.a.e] (tx.t[0].a.clk); logic clk; tv u (clk); tv #(3) w (clk); logic [3:0] v; initial begin u.a.e = u.a.cb.e; u.a.e = w.a.e; {>>{v}} = w.h.q; w.a.s = u.a.s; end endmodule")
	f.Add("interface i #(type T = int) (); typedef enum {A, B} e; e x, ar[2]; T par; function automatic void f(ref e z); endfunction endinterface module d (i p); i #(p.e) s (), r (); initial s.par = r.par; endmodule module c (i p); d y (p); initial begin c.y.p.x = p.x; p.f(tx.q.x); end endmodule module tx; i q (), z [2] (); c u (q), w (z[1]); if (1) begin : g i k (); end initial begin q.ar = u.p.ar; z[1].x = w.y.p.x; tx.g.k.x = $root.tx.q.x; tx.z[0].x = z[1].x; end typedef int h[0:]; h v; endmodule")
	f.Add("class d #(type T = int, int N = 2); rand T a[N]; rand real r; constraint k { unique {a, r, a[0][N]}; foreach (a[i, j]) unique {a[i], r[i]}; } extern constraint o; function void f(); foreach (a[i, , j]) ; endfunction endclass constraint d::o { unique {r, a[0:N]}; } module m #(type T = d#(real)); d #(T) x; d #(logic [2:0], 3) y; d z; wire [2:0] o; pullup g [$bits(T)] (o); buf h [0] (o, o); endmodule")
	// Nested modules with an implicit instance, named from everywhere and leading
	// back to the module around them, and ones that have none (LRM 23.4, 24.3).
	f.Add("interface b; program p; initial q.x = 1; program q; int x; endprogram endprogram endinterface module o #(int N = 2); int s, a [3]; module i #(int P = N, type T = logic [P:0]); T q [P]; module j; int s; initial begin s = i.q[0]; a = i.q; end if (N > 0) begin : g o #(N-1) u(); end endmodule defparam j.X = P; endmodule defparam i.P = N + 1, k.i.P = 2; module k(); i u(); module i; int q; endmodule endmodule module n #(int V) (input [V-1:0] x); string s; class C #(int W = V); int z [W-1]; endclass C#(1) c; initial begin s = i.q; q.y = 1; i.no = 2; n.s = x; end n #(V) u(x); if (V) begin : q int y; end endmodule module l; l u(); endmodule b f(); initial a = i.q; endmodule module top; o #(1) x(); o y(); defparam x.i.P = 3; module o; endmodule bind o l z(); endmodule")
	f.Add("module top; module a; module b; endmodule module b2; endmodule endmodule module c; endmodule endmodule bind b a z(); bind b2 a w(); bind c b y(); bind c b2 y2();")
	f.Add("module b; endmodule module c; endmodule module top; module a; module b; endmodule endmodule module c; endmodule endmodule bind c b y(); bind b a z();")
	f.Add("module a; endmodule module b; module a; endmodule endmodule module top; a x(); b y(); endmodule bind a b p(), q(); bind b a r(); bind b : top.y, top.y, top.x.p a s();")
	f.Add("module top; module i; endmodule if (1) bind top.i x a(); else bind top.i y a(); endmodule module x; endmodule module y; endmodule bind top.i.a y b(); bind top.i x i(); bind top x i();")
	// Drivers that only elaboration places: nested modules in generate blocks
	// and bound ones that write a variable outside them (LRM 6.5, 23.4).
	f.Add("int w; package p; int k; endpackage module o #(int N = 2) (); import p::*; int v; logic [7:0] e [N]; function void f(); v = 1; endfunction module d(output int o); assign o = 1; endmodule module i #(int P = N); assign e[P] = 1; assign w = P; always_comb begin f(); k = 2; end module j; d x(.o(v)); assign e[N-1][P:0] = 0; endmodule if (P > 1) j y(); for (genvar g = 0; g < P; g++) begin : l int v; j z(); assign v = 3; end endmodule for (genvar g = 0; g < N; g++) if (g) i #(g) u(); else begin : h i u(); end initial $readmemh(\"f\", e); assign v = 2; assign e[0] = 1; endmodule module top; o a(); o #(3) b(); assign w = 1; endmodule bind top.a i #(1) q(); bind o : top.b d r(.o(v));")
	f.Add("module i(,a,); input a; endmodule module top; i u(,x,); i v(,,,); i w(.a()); i z(.*); endmodule")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("f.sv", src, nil)
		file, _ := parser.Parse("f.sv", toks)
		c := sema.NewCompilation(sema.Options{})
		c.AddFile(file)
		// The name check notes the upward names elaboration then checks.
		c.Model().CheckNames()
		Elaborate(context.Background(), c, Options{MaxDepth: 12, MaxInstances: 2000, MaxGenerateIters: 200, MaxSteps: 20000})
		Elaborate(context.Background(), c, Options{MaxDepth: 12, MaxInstances: 2000, MaxGenerateIters: 200, MaxSteps: 20000, KeepUnresolved: true})
		Elaborate(context.Background(), c, Options{MaxDepth: 12, MaxInstances: 2000, MaxGenerateIters: 200, MaxSteps: 20000, CheckAssignments: true})
		// Nothing in a short source without parameters, arrays and loops can
		// make many instances: elaboration would be going round in it.
		if len(src) < 200 && !strings.ContainsAny(src, "0123456789#`") && !strings.Contains(src, "for") && !strings.Contains(src, "param") {
			if d, _ := Elaborate(context.Background(), c, Options{MaxInstances: 20000}); d.Count > 10000 {
				t.Errorf("%d instances from a source of %d bytes", d.Count, len(src))
			}
		}
	})
}

func TestIndexedPartSelectWidthMustBePositive(t *testing.T) {
	src := `module leaf #(parameter W = 4) (input [15:0] a, output [15:0] y);
  assign y[3 +: W] = a[8 -: W];
endmodule
module top; wire [15:0] a, y1, y2;
  leaf #(.W(4)) good (a, y1);
  leaf #(.W(0)) bad (a, y2);
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	var got []string
	for _, d := range ds {
		if d.Code == diag.CodeInvalidExpression {
			got = append(got, d.Message)
		}
	}
	if len(got) != 2 {
		t.Fatalf("want an error for each of the two selects of the W=0 instance only, got %v", ds)
	}
}

// Each specialization selects a block using matching types (LRM 6.23,
// 6.22.1, 27.5). Check the tree because selecting nothing can be silent.
func TestTypeCaseGenerate(t *testing.T) {
	d := mustElab(t, `module m #(type T = int);
  case (type(T))
    type(int): begin : integral wire a; end
    type(real): begin : floating wire b; end
    default: begin : other wire c; end
  endcase
endmodule
module top; m i(); m#(real) r(); m#(bit) b(); endmodule`, Options{})
	const want = `top : top
  i : m
    integral
  r : m
    floating
  b : m
    other
`
	if got := tree(d); got != want {
		t.Errorf("type case generated\n%s\nwant\n%s", got, want)
	}
}
