package elab

import (
	"fmt"
	"strings"
	"testing"
)

// A limit tripped by one parameter must stay inside that evaluation (LRM
// 13.4.1 return-variable reads, and the per-evaluation step budget).
func TestReturnVariableMemberRead(t *testing.T) {
	for name, body := range map[string]string{
		"member read":     "build = '{a: 1, b: 2}; build.a = build.b;",
		"compound assign": "build = '{a: 1, b: 2}; build.a += 5;",
	} {
		t.Run(name, func(t *testing.T) {
			src := `package p;
  typedef struct { int a; int b; } st_S;
  function automatic st_S build();
    ` + body + `
    return build;
  endfunction
endpackage
module child #(parameter int N = 1, parameter int M = 1) ();
endmodule
module mid #(parameter int N = 7);
  localparam int K = 8;
  localparam p::st_S S = p::build();
  child #(.N(N), .M(K)) u_c ();
endmodule
module top; mid #(.N(3)) u_m (); endmodule
`
			d := mustElab(t, src, Options{})
			c := d.Find("top.u_m.u_c")
			if got := paramStr(c, "N"); got != "32'sh00000003" {
				t.Errorf("N = %s", got)
			}
			if got := paramStr(c, "M"); got != "32'sh00000008" {
				t.Errorf("M = %s", got)
			}
		})
	}
}

func TestLimitDoesNotPoisonLaterParameters(t *testing.T) {
	src := `module child #(parameter int N = 1) ();
endmodule
module mid;
  function automatic int heavy();
    int s = 0;
    for (int i = 0; i < 100000; i++) s += i;
    return s;
  endfunction
  localparam int A = heavy();
  localparam int K = 8;
  localparam int L = K + 1;
  child #(.N(K)) u_c ();
endmodule
module top; mid u_m (); endmodule
`
	d, ds := elaborate(t, src, Options{MaxSteps: 10000})
	if len(ds) != 1 || ds[0].Code != "constant-limit" {
		t.Fatalf("diagnostics: %v", ds)
	}
	m := d.Find("top.u_m")
	for name, want := range map[string]string{"K": "32'sh00000008", "L": "32'sh00000009", "A": "<invalid>"} {
		if got := paramStr(m, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	if got := paramStr(d.Find("top.u_m.u_c"), "N"); got != "32'sh00000008" {
		t.Errorf("u_c.N = %s", got)
	}
}

// A real recursive call is still reported, with or without arguments.
func TestRecursionStillReported(t *testing.T) {
	src := `module mid;
  function automatic int f(int x); return f(x); endfunction
  function automatic int g(); return g(); endfunction
  localparam int A = f(1);
  localparam int B = g();
endmodule
module top; mid u_m (); endmodule
`
	_, ds := elaborate(t, src, Options{})
	n := 0
	for _, d := range ds {
		if d.Code == "constant-limit" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("want 2 constant-limit diagnostics, got %v", ds)
	}
}

// Calls with repeated arguments run the body once (counted through the step
// budget: 40 calls of a loop-heavy function fit in a budget that one-by-one
// runs would exceed).
func TestConstantCallsAreMemoised(t *testing.T) {
	src := `module mid;
  function automatic int heavy(int k);
    int s = 0;
    for (int i = 0; i < 500; i++) s += i + k;
    return s;
  endfunction
  function automatic int many();
    int t = 0;
    for (int j = 0; j < 40; j++) t += heavy(3);
    return t;
  endfunction
  localparam int A = many();
endmodule
module top; mid u_m (); endmodule
`
	d := mustElab(t, src, Options{MaxSteps: 20000})
	if got := paramStr(d.Find("top.u_m"), "A"); got != "32'sh004d0e90" {
		t.Errorf("A = %s", got)
	}
}

// A helper modifying a static property disqualifies the caller even
// when both calls execute (LRM 13.4.3).
func TestStaticWriteInClassHelper(t *testing.T) {
	src := `class C;
  static int n = 0;
  static function int next();
    n++;
    return n;
  endfunction
endclass
module mid;
  function automatic int two();
    int a = C::next();
    int b = C::next();
    return a * 10 + b;
  endfunction
  localparam int A = two();
endmodule
module top; mid u_m (); endmodule
`
	d, ds := elaborate(t, src, Options{})
	if len(ds) != 1 || ds[0].Clause != "13.4.3" {
		t.Fatalf("expected a nonlocal write, got %v", ds)
	}
	if got := paramStr(d.Find("top.u_m"), "A"); got != "<invalid>" {
		t.Errorf("A = %s, want no constant", got)
	}

	pure := strings.Replace(src, "n++;\n    return n;", "return 2;", 1)
	d = mustElab(t, pure, Options{})
	if got := paramStr(d.Find("top.u_m"), "A"); got != "32'sh00000016" {
		t.Errorf("A = %s, want 22", got)
	}
}

// An instance-level parameter read in a generate loop is evaluated once; a
// generate-scope one still sees its genvar.
func TestGenerateSharesInstanceParameters(t *testing.T) {
	src := `module leaf #(parameter int P = 0, parameter int Q = 0) ();
endmodule
module mid;
  function automatic int heavy();
    int s = 0;
    for (int i = 0; i < 1000; i++) s += 1;
    return s;
  endfunction
  localparam int B = heavy();
  for (genvar g = 0; g < 50; g++) begin : gen
    localparam int Q = g * 2;
    leaf #(.P(B), .Q(Q)) u_l ();
  end
endmodule
module top; mid u_m (); endmodule
`
	// 50 re-evaluations of B would need over 50,000 steps.
	d := mustElab(t, src, Options{MaxSteps: 20000})
	for _, g := range []int{0, 7, 49} {
		n := d.Find("top.u_m.gen[" + itoa(g) + "].u_l")
		if n == nil {
			t.Fatalf("no node for gen[%d]", g)
		}
		if got := paramStr(n, "P"); got != "32'sh000003e8" {
			t.Errorf("gen[%d] P = %s", g, got)
		}
		want := "32'sh" + hex8(g*2)
		if got := paramStr(n, "Q"); got != want {
			t.Errorf("gen[%d] Q = %s, want %s", g, got, want)
		}
	}
}

func hex8(i int) string { return fmt.Sprintf("%08x", i) }
