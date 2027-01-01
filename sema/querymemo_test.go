package sema

import (
	"fmt"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// Instance.Query and EvalBound remember their answers: asked again, they give
// the same tree and value, equal to what a fresh Instance works out.
func TestInstanceQueryMemo(t *testing.T) {
	m, c := model(t, "module top #(parameter W = 4); logic [W-1:0] v; logic [7:0] w; endmodule")
	sc := defScope(t, m, c, "top")
	env := &Env{Params: map[*Symbol]Const{sc.Lookup("W").Symbol: mustEval(t, m, sc, "6")}}
	in := m.NewInstance(env)
	for _, src := range []string{"v", "v + w", "W * 2", "nothere + 1", "$bits(v)"} {
		e := parseExprText(t, src)
		a, ads := in.Query(sc, e)
		b, bds := in.Query(sc, e)
		if a != b || fmt.Sprint(ads) != fmt.Sprint(bds) {
			t.Errorf("%s: a second Query gave another answer", src)
		}
		fresh, fds := m.NewInstance(&Env{Params: env.Params}).Query(sc, e)
		if a.Type().String() != fresh.Type().String() || fmt.Sprint(ads) != fmt.Sprint(fds) {
			t.Errorf("%s: remembered %s %v, fresh %s %v", src, a.Type(), ads, fresh.Type(), fds)
		}
		c1, cds1 := in.EvalBound(a)
		c2, cds2 := in.EvalBound(a)
		if c1.String() != c2.String() || fmt.Sprint(cds1) != fmt.Sprint(cds2) {
			t.Errorf("%s: a second EvalBound gave %v, first %v", src, c2, c1)
		}
	}
}

// Binding an expression in a context widens its operands (propagate), but a
// remembered tree is never part of a larger one: querying an operand, then the
// expression around it, leaves the operand's answer as it was.
func TestInstanceQueryMemoUnchangedByContext(t *testing.T) {
	m, c := model(t, "module top; logic [15:0] w; logic [3:0] n; endmodule")
	sc := defScope(t, m, c, "top")
	in := m.NewInstance(nil)
	parent := parseExprText(t, "w + (n + '1)").(*ast.Binary)
	child := parent.Y
	before, _ := in.Query(sc, child)
	want := before.Type().String()
	whole, _ := in.Query(sc, parent)
	if w, _ := Bits(whole.Type()); w != 16 {
		t.Fatalf("the sum is %d bits, want 16", w)
	}
	after, _ := in.Query(sc, child)
	if after != before || after.Type().String() != want {
		t.Errorf("the operand's remembered tree changed: %s, then %s", want, after.Type())
	}
	if w, _ := Bits(after.Type()); w != 4 {
		t.Errorf("the operand alone is %d bits, want 4", w)
	}
}

// FuzzInstanceQueryMemo checks, for any expression, that a remembered answer
// is the one a fresh Instance gives, and that nothing panics.
func FuzzInstanceQueryMemo(f *testing.F) {
	for _, s := range []string{"v", "v + w", "{v, w}", "w[3 -: 2]", "'1 + v", "v ? w : 1'b0", "$clog2(W)", "nothere.x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("e.sv", src, nil)
		e, errs := parser.ParseExpr(toks)
		if len(errs) != 0 || e == nil {
			return
		}
		m, c := model(t, "module top #(parameter W = 4); logic [W-1:0] v; logic [7:0] w; endmodule")
		sc := defScope(t, m, c, "top")
		in := m.NewInstance(nil)
		a, ads := in.Query(sc, e)
		b, bds := in.Query(sc, e)
		fresh, fds := m.NewInstance(nil).Query(sc, e)
		if a != b || fmt.Sprint(ads) != fmt.Sprint(bds) || a.Type().String() != fresh.Type().String() || fmt.Sprint(ads) != fmt.Sprint(fds) {
			t.Errorf("%q: remembered %s %v, fresh %s %v", src, a.Type(), ads, fresh.Type(), fds)
		}
		c1, _ := in.EvalBound(a)
		if c2, _ := in.EvalBound(a); c1.String() != c2.String() {
			t.Errorf("%q: EvalBound gave %v then %v", src, c1, c2)
		}
	})
}

// FuzzQueryCaseValues exercises context propagation without changing an earlier
// standalone query of the selector or its items (LRM 12.5, 11.8.2).
func FuzzQueryCaseValues(f *testing.F) {
	f.Add("v + v", "2'd3 + 2'd1", "3'd5")
	f.Add("v", "'1", "32'd0")
	f.Add("v", "missing", "0")
	f.Add("v", "1.5", "0")
	f.Add("v", `{200000{"a"}}`, "0")
	f.Fuzz(func(t *testing.T, selector, a, b string) {
		parse := func(src string) ast.Expr {
			toks, _ := preprocessor.Preprocess("e.sv", src, nil)
			e, errs := parser.ParseExpr(toks)
			if len(errs) != 0 {
				return nil
			}
			return e
		}
		s, x, y := parse(selector), parse(a), parse(b)
		if s == nil || x == nil || y == nil {
			return
		}
		m, c := model(t, "module top; logic [1:0] v; endmodule")
		sc := defScope(t, m, c, "top")
		in := m.NewInstance(nil)
		cs := &ast.Case{Kind: "case", Subject: s, Items: []ast.CaseItem{{Exprs: []ast.Expr{x, y}}}}
		be, _ := in.Query(sc, s)
		original := be.Type()
		w, _, vs := in.QueryCaseValues(sc, cs)
		if w != 0 && (len(vs) != 2 || vs[0].Width() != vs[1].Width() || vs[0].Width() < w) {
			t.Fatalf("selector width %d, items %v", w, vs)
		}
		if be.Type() != original {
			t.Error("case changed the type of a prior query")
		}
	})
}

// Ordinary case uses all operand types, but reads values only through the
// first match (LRM 12.5, 11.8.2). Floating values cannot describe bit coverage.
func TestRealCaseQueries(t *testing.T) {
	m, c := model(t, "module top; localparam shortreal S = 16777216.0; real v; endmodule")
	sc := defScope(t, m, c, "top")
	in := m.NewInstance(nil)
	for _, tc := range []struct {
		subject, first, second string
		want                   int
	}{
		{"1.5", "1.5", "v", 0},
		{"1.5", "1", "2", -1},
		{"4'shf", "4'hf", "-1.0", 1},
		{"4'b1x0z", "8", "0.0", 0},
		{"4'hf + 4'h1", "16", "0.0", 1},
		{"64'd9007199254740993", "64'd9007199254740992", "1.5", 0},
		{"S", "16777217", "16777216", 0},
		{"S", "16777217", "16777216.0", 1},
		{"16777217", "16777216", "S", 0},
	} {
		s := parseExprText(t, tc.subject)
		x, y := parseExprText(t, tc.first), parseExprText(t, tc.second)
		if i, ok := in.QueryCase(sc, s, []ast.Expr{x, y}); !ok || i != tc.want {
			t.Errorf("%+v: QueryCase gave %d, %t", tc, i, ok)
		}
		cs := &ast.Case{Kind: "case", Subject: s, Items: []ast.CaseItem{
			{Default: true}, {Exprs: []ast.Expr{x}}, {Exprs: []ast.Expr{y}},
		}}
		if i, known, runs := in.QueryCaseItem(sc, cs); !known || runs || i != tc.want+1 {
			t.Errorf("%+v: QueryCaseItem gave %d, %t, %t", tc, i, known, runs)
		}
		if w, _, vs := in.QueryCaseValues(sc, cs); w != 0 || vs != nil {
			t.Errorf("%+v: unexpected bit coverage %d, %v", tc, w, vs)
		}
	}
}

// A failed selector or label must keep its diagnostic when a later generate
// label also violates LRM 11.2.1. Size queries require a fixed type (LRM 20.7).
func TestGenerateCaseItemDiagnostics(t *testing.T) {
	m, c := model(t, `package p;
  int z;
  localparam int P = 2;
endpackage
module top;
  int b[], v, w, a[4];
  function automatic int g(); return v; endfunction
  function automatic int read_z(); return p::z; endfunction
  function automatic int read_p(); return p::P; endfunction
endmodule`)
	sc := defScope(t, m, c, "top")
	for _, tc := range []struct {
		subject, first, second, want string
	}{
		{"1", "$size(b)", "w", "[20.7 11.2.1]"},
		{"v", "1", "w", "[11.2.1 11.2.1]"},
		{"1", "w", "1", "[11.2.1]"},
		{"1.5", "1.5", "$size(b, 2)", "[20.7]"},
		{"1.5", "1.5", "$size(b[0])", "[20.7]"},
		{"1.5", "1.5", "$bits(b)", "[20.6.2]"},
		{"1.5", "1.5", "$size(a, w)", "[11.2.1]"},
		{"1.5", "1.5", "$size(a, 1)", "[]"},
		{"1.5", "1.5", "g()", "[11.2.1]"},
		{"1.5", "1.5", "read_z()", "[11.2.1]"},
		{"1.5", "1.5", "read_p()", "[]"},
		{"1.5", "1.5", `$fopen("file")`, "[11.2.1]"},
	} {
		items := []ast.Expr{parseExprText(t, tc.first), parseExprText(t, tc.second)}
		i, ok, ds := m.EvalCase(sc, parseExprText(t, tc.subject), items, nil)
		var got []string
		for _, d := range ds {
			got = append(got, d.Clause)
		}
		if fmt.Sprint(got) != tc.want || ok != (tc.want == "[]") || ok && i != 0 {
			t.Errorf("%+v: item %d, ok %t, diagnostics %v", tc, i, ok, ds)
		}
	}
}

// Type references compare without reading the variable (LRM 6.23). A
// label's index and its statement's index can differ (LRM 12.5).
func TestTypeCaseQueries(t *testing.T) {
	m, c := model(t, "module top #(type T = int); byte v; endmodule")
	sc := defScope(t, m, c, "top")
	in := m.NewInstance(nil)
	for _, tc := range []struct {
		subject, first, second string
		index, item            int
		known                  bool
	}{
		{"(type(v))", "type(int)", "type(bit signed [7:0])", 1, 1, true},
		{"type(v)", "type(byte)", "type(v)", 0, 1, true},
		{"type(v)", "type(v)", "type(T)", 0, 1, true},
		{"type(v)", "type(int)", "type(bit signed [0:7])", -1, 0, true},
		{"type(T)", "type(T)", "type(int)", -1, -1, false},
		{"type(v)", "type(T)", "type(v)", -1, -1, false},
		{"type(v)", "type(v)", "1", -1, -1, false},
		{"1", "1", "type(v)", -1, -1, false},
	} {
		subject := parseExprText(t, tc.subject)
		labels := []ast.Expr{parseExprText(t, tc.first), parseExprText(t, tc.second)}
		cs := &ast.Case{Kind: "case", Subject: subject, Items: []ast.CaseItem{{Default: true}, {Exprs: labels}}}
		if i, ok := in.QueryCase(sc, subject, labels); i != tc.index || ok != tc.known {
			t.Errorf("%+v: QueryCase gave %d, %t", tc, i, ok)
		}
		if i, ok, runs := in.QueryCaseItem(sc, cs); i != tc.item || ok != tc.known || runs {
			t.Errorf("%+v: QueryCaseItem gave %d, %t, %t", tc, i, ok, runs)
		}
		if w, _, vs := in.QueryCaseValues(sc, cs); w != 0 || vs != nil {
			t.Errorf("%+v: unexpected bit coverage %d, %v", tc, w, vs)
		}
	}
	cs := &ast.Case{Kind: "case", Subject: parseExprText(t, "v"), Items: []ast.CaseItem{{Exprs: []ast.Expr{parseExprText(t, "1")}}}}
	if i, known, runs := in.QueryCaseItem(sc, cs); i != -1 || known || !runs {
		t.Errorf("runtime case gave %d, %t, %t", i, known, runs)
	}
}

// A type expression has to bind even when the selector is not known or a
// previous label already matches (LRM 6.23, 11.3, 12.5).
func TestTypeCaseLabelDiagnostics(t *testing.T) {
	m, c := model(t, "module top #(type T = int); int arr[2]; endmodule")
	sc := defScope(t, m, c, "top")
	for _, selector := range []string{"type(int)", "type(T)"} {
		items := []ast.Expr{parseExprText(t, "type(int)"), parseExprText(t, "type(arr + 1)")}
		i, ok, ds := m.EvalCase(sc, parseExprText(t, selector), items, nil)
		if ok || i != -1 || len(ds) != 1 || ds[0].Clause != "11.3" {
			t.Errorf("%s: item %d, known %t, diagnostics %v", selector, i, ok, ds)
		}
	}
}
