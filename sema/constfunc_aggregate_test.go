package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Constant functions hold and return unpacked structs and fixed-size arrays,
// and assign their members and elements (LRM 13.4.3, 7.2, 7.4).
const aggFuncs = `
module top;
  typedef struct { int a; int b; } e_t;
  typedef struct { int c; } inner_t;
  typedef struct { inner_t b; } mid_t;
  typedef struct { int n; int w; e_t arr [3]; logic [7:0] vec; int grid [2][3]; mid_t a; } cfg_t;
  typedef struct packed { logic [3:0] hi; logic [3:0] f; } pk_t;
  typedef e_t list_t [3];
  typedef event u_t;

  localparam e_t SRC [3] = '{'{a:0, b:10}, '{a:2, b:20}, '{a:1, b:30}};
  localparam pk_t PK = 8'h25;

  function automatic cfg_t blank();
    cfg_t z = '{default: 0};
    return z;
  endfunction
  function automatic int read_before();
    cfg_t c;
    return c.n + c.arr[2].b;
  endfunction
  function automatic logic [7:0] vec_before();
    cfg_t c;
    return c.vec;
  endfunction
  function automatic int nested();
    cfg_t c = blank();
    c.arr[1].a = 7;
    c.a.b.c = 4;
    c.grid[1][2] = 6;
    c.vec[3] = 1;
    c.arr[2] = '{a:5, b:6};
    return c.arr[1].a + c.a.b.c + c.grid[1][2] + c.vec + c.arr[2].b + c.grid[0][0];
  endfunction
  function automatic int copy_param();
    e_t l [3];
    l = SRC;
    l[0].b = 99;
    return l[0].b + SRC[0].b;
  endfunction
  function automatic int copy_local();
    e_t x, y;
    x = '{a:1, b:2};
    y = x;
    y.a = 5;
    return x.a * 10 + y.a;
  endfunction
  function automatic int fill_loop();
    list_t l = '{default: '{a:0, b:0}};
    for (int i = 0; i < 3; i++) l[SRC[i].a] = SRC[i];
    return l[0].b * 100 + l[1].b + l[2].b * 1000;
  endfunction
  function automatic logic [7:0] packed_local();
    pk_t tmp;
    tmp = '0;
    tmp.f = 5;
    tmp.hi[1] = 1;
    return tmp;
  endfunction
  function automatic int packed_read();
    pk_t tmp;
    tmp = '0;
    tmp.f = 5;
    return tmp.f;
  endfunction
  function automatic e_t by_name();
    by_name.a = 3;
    by_name.b = 4;
  endfunction
  function automatic e_t by_return();
    e_t r;
    r.b = 8;
    r.a = 1;
    return r;
  endfunction
  localparam e_t BN = by_name();
  localparam e_t BR = by_return();
  function automatic int out_of_range();
    e_t l [3];
    l = SRC;
    l[5].a = 1;
    l[-1] = '{a:9, b:9};
    return l[2].b;
  endfunction
  function automatic int big_fill();
    int big [1000];
    for (int i = 0; i < 1000; i++) big[i] = i;
    return big[999] + big[0] + big[500];
  endfunction
  function automatic int compound();
    e_t x = '{a:1, b:2};
    x.a += 10;
    x.b++;
    return x.a * 10 + x.b;
  endfunction
  function automatic int holds_union();
    u_t u;
    return 0;
  endfunction
  typedef int ramp_t [4096];
  function automatic ramp_t ramp();
    ramp_t r;
    foreach (r[i]) r[i] = i;
    return r;
  endfunction
  localparam ramp_t RAMP = ramp();
  function automatic int copy_forever();
    int a [4096] = RAMP;
    int b [4096];
    for (int i = 0; i < 50; i++) begin b = a; a = b; end
    return 0;
  endfunction
  function automatic int no_member();
    e_t x;
    x.zz = 1;
    return 0;
  endfunction
endmodule
`

func TestConstantFunctionAggregates(t *testing.T) {
	m, c := model(t, aggFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct{ expr, want string }{
		{"read_before()", "32'sh00000000"},
		{"vec_before()", "8'bxxxxxxxx"},
		{"nested()", "32'sh0000001f"},      // 7 + 4 + 6 + 8 + 6 + 0
		{"copy_param()", "32'sh0000006d"},  // 99 + 10
		{"copy_local()", "32'sh0000000f"},  // 1*10 + 5
		{"fill_loop()", "32'sh00005226"},   // 10*100 + 30 + 20*1000
		{"packed_local()", "8'h25"},        // hi = 0010, f = 0101
		{"packed_read()", "32'sh00000005"}, // a 4-bit member read back
		{"BN.a * 10 + BN.b", "32'sh00000022"},
		{"BR.a * 10 + BR.b", "32'sh00000012"},
		{"out_of_range()", "32'sh0000001e"}, // 30: the stores outside were ignored
		{"big_fill()", "32'sh000005db"},     // 999 + 0 + 500
		{"compound()", "32'sh00000071"},     // 11*10 + 3
		{"PK.f", "4'h5"},
		{"PK.hi", "4'h2"},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != tc.want {
			t.Errorf("%s = %v, want %s", tc.expr, got, tc.want)
		}
	}
	for _, tc := range []struct{ expr, msg string }{
		{"holds_union()", "has type u_t, which a constant function cannot hold"},
		{"no_member()", `no member "zz"`},
	} {
		_, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant || !strings.Contains(ds[0].Message, tc.msg) {
			t.Errorf("%s: want %q, got %v", tc.expr, tc.msg, ds)
		}
	}
}

// Copying a large aggregate counts against the step budget: the loop runs a
// few hundred statements, under the limit of 1000, but 100 copies of a
// 4096-element array of different values are far more work than that. (One
// whose elements repeat is compact and costs what its items do.) RAMP is
// worked out first, on its own budget.
func TestConstantFunctionAggregateCopiesCount(t *testing.T) {
	m, c := model(t, aggFuncs)
	top := defScope(t, m, c, "top")
	ramp, _ := top.Own("RAMP")
	if _, ds := m.ParamValue(ramp, nil); len(ds) != 0 {
		t.Fatal(ds)
	}
	_, ds := m.Eval(top, parseExprText(t, "copy_forever()"), &Env{MaxSteps: 1000})
	if len(ds) == 0 || ds[0].Code != diag.CodeConstantLimit {
		t.Fatalf("want %s, got %v", diag.CodeConstantLimit, ds)
	}
}

// TestPackedPatternConstant evaluates an assignment pattern of a packed struct
// or array to one vector, first item most significant (LRM 10.9), so it can
// be concatenated, indexed and selected as black-parrot's configuration
// tables are.
func TestPackedPatternConstant(t *testing.T) {
	m, c := model(t, `
package p;
  typedef struct packed { logic [3:0] hi; logic [3:0] lo; } s_t;
  localparam s_t D = '{hi: 4'h2, lo: 4'h5};
  localparam s_t E = '{hi: 4'h7, default: 0};
  parameter s_t [3:0] ALL = {E, D};
  localparam logic [1:0][3:0] V = '{4'ha, 4'hb};
  localparam logic [0:1][3:0] U = '{default: 4'h3};
endpackage`)
	pkg := defScope(t, m, c, "p")
	for _, tc := range []struct{ expr, want string }{
		{"D", "8'h25"},
		{"E", "8'h70"},
		{"ALL[1].hi", "4'h7"},
		{"ALL[0]", "8'h25"},
		{"V", "8'hab"},
		{"V[1]", "4'ha"},
		{"U", "8'h33"},
	} {
		got, ds := m.Eval(pkg, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != tc.want {
			t.Errorf("%s = %v, want %s", tc.expr, got, tc.want)
		}
	}
}

// TestIndexKeyedPatternConstant evaluates array patterns with index keys
// (LRM 10.9.1): an index:value item sets that element and default the rest,
// counted from the left bound, at any depth, as cva5 writes its writeback
// groups inside a struct parameter.
func TestIndexKeyedPatternConstant(t *testing.T) {
	m, c := model(t, `
package p;
  typedef enum logic [3:0] {A, B, C} e_t;
  typedef e_t [2:0][1:0] g_t;
  typedef struct packed { int unsigned N; g_t G; } cfg_t;
  typedef struct { int unsigned N; g_t G; } ucfg_t;
  localparam g_t G = '{0: '{0: B, default: A}, 1: '{1: C, default: A}, default: '{default: A}};
  localparam cfg_t D = '{N: 2, G: '{0: '{0: B, default: A}, 1: '{1: C, default: A}, default: '{default: A}}};
  localparam ucfg_t UD = '{N: 2, G: G};
  localparam int UP [0:3] = '{2: 7, 0: 5, default: 1};
  localparam int DOWN [3:0] = '{2: 7, 0: 5, default: 1};
  localparam logic [7:0] BITS = '{7: 1, 0: 1, default: 0};
  localparam int K = 3;
  localparam int BYNAME [4] = '{K: 9, default: 0};
  function automatic int count(input g_t ids);
    count = 0;
    for (int i = 0; i < 3; i++)
      for (int j = 0; j < 2; j++)
        if (ids[i][j] != A) count++;
  endfunction
endpackage`)
	pkg := defScope(t, m, c, "p")
	for _, tc := range []struct{ expr, want string }{
		{"G", "24'h002001"}, // G[2] all A, G[1][1] = C, G[0][0] = B
		{"G[1][1]", "4'h2"},
		{"G[0][0]", "4'h1"},
		{"D.G", "24'h002001"},
		{"D.G[1][1]", "4'h2"},
		{"UD.G[0][0]", "4'h1"},
		{"count(D.G)", "32'sh00000002"},
		{"UP[0] * 100 + UP[1] * 10 + UP[2]", "32'sh00000205"}, // 500 + 10 + 7
		{"DOWN[0] * 100 + DOWN[1] * 10 + DOWN[2]", "32'sh00000205"},
		{"BITS", "8'h81"},
		{"BYNAME[3] + BYNAME[0]", "32'sh00000009"},
	} {
		got, ds := m.Eval(pkg, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != tc.want {
			t.Errorf("%s = %v, want %s", tc.expr, got, tc.want)
		}
	}
	// An index outside the array, or given twice, is an error (LRM 10.9.1).
	for src, msg := range map[string]string{
		"module m; int a [0:3]; initial a = '{4: 1, default: 0}; endmodule": "index 4 is outside the array's range [0:3]",
		"module m; logic [3:0] v = '{1: 1, 1: 0, default: 0}; endmodule":    "index 1 is given twice",
	} {
		m, _ := model(t, src)
		found := false
		for _, d := range m.CheckStatements() {
			found = found || strings.Contains(d.Message, msg)
		}
		if !found {
			t.Errorf("%s: no error containing %q", src, msg)
		}
	}
}

// TestConditionalPatternConstant evaluates "c ? '{...} : '{...}", each branch
// a pattern of the target's type (LRM 11.4.11), as black-parrot picks its
// network coordinate layout.
func TestConditionalPatternConstant(t *testing.T) {
	m, c := model(t, `
module top;
  localparam bit T = 0;
  localparam int POS [2:0] = T ? '{5, 3, 0} : '{6, 2, 0};
  localparam int NEST [1:0] = T ? '{1, 1} : (!T ? '{2, 3} : '{4, 4});
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct{ expr, want string }{
		{"POS[2]", "32'sh00000006"},
		{"POS[1]", "32'sh00000002"},
		{"NEST[0]", "32'sh00000003"},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != tc.want {
			t.Errorf("%s = %v, want %s", tc.expr, got, tc.want)
		}
	}
}

// TestPackageParameterEvaluatedOnce keeps a package parameter's value in the
// model, as no instance can override it: a second environment reads it back
// rather than evaluating it again, while a module parameter is not shared.
func TestPackageParameterEvaluatedOnce(t *testing.T) {
	m, c := model(t, `
package p; localparam int A = 6 * 7; endpackage
module top #(parameter int W = 1); endmodule`)
	pkg := defScope(t, m, c, "p")
	top := defScope(t, m, c, "top")
	a, _ := pkg.Own("A")
	w, _ := top.Own("W")
	for i := 0; i < 2; i++ {
		got, ds := m.ParamValue(a, nil)
		if v, ok := got.Int64(); len(ds) != 0 || !ok || v != 42 {
			t.Fatalf("A = %v %v", got, ds)
		}
	}
	m.ParamValue(w, nil)
	if _, ok := m.pkgParams.Load(a); !ok {
		t.Error("package parameter not kept")
	}
	if _, ok := m.pkgParams.Load(w); ok {
		t.Error("module parameter kept with the package ones")
	}
}

// TestFunctionNameIsResultVariable reads a function's own name inside its
// body as the variable holding its result (LRM 13.4.1), as HardFloat's clog2
// counts with it, including with a non-ANSI argument declaration.
func TestFunctionNameIsResultVariable(t *testing.T) {
	m, c := model(t, `
module top;
  function integer clog2;
    input integer fa;
    begin
      fa = fa - 1;
      for (clog2 = 0; fa > 0; clog2 = clog2 + 1) fa = fa >> 1;
    end
  endfunction
  function int twice(int v); twice = v; twice = twice * 2; endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct{ expr, want string }{
		{"clog2(16)", "32'sh00000004"},
		{"clog2(17)", "32'sh00000005"},
		{"twice(21)", "32'sh0000002a"},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != tc.want {
			t.Errorf("%s = %v, want %s", tc.expr, got, tc.want)
		}
	}
}

// An integer atom is a simple bit vector (LRM 6.11.1), so it takes an array
// pattern as a vector with a range does, one item per bit (LRM 10.9.1); a
// pattern with more items than bits is still an error.
func TestPatternOnIntegerAtom(t *testing.T) {
	m, c := model(t, `
module top;
  int a = int'{default: 1};
  byte b = '{default: 0};
  integer d = '{default: 1'b1};
  int e = '{33{1'b0}};
endmodule`)
	top := defScope(t, m, c, "top")
	_ = top
	ds := m.CheckStatements()
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "33 items for 32 elements") {
		t.Errorf("want one 33-for-32 diagnostic, got %v", ds)
	}
}
