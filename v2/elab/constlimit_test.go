package elab

import "testing"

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
