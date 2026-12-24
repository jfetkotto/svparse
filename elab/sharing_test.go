package elab

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// compareSharing elaborates src with and without sharing and fails if the
// designs or diagnostics differ. It returns how many instances were copied.
func compareSharing(t *testing.T, name, src string, opts Options) int {
	t.Helper()
	exactOpts, fastOpts := opts, opts
	exactOpts.DisableSharing = true
	exact, dsE := elaborateLenient(name, src, exactOpts)
	fast, dsF := elaborateLenient(name, src, fastOpts)
	a, b := Dump(exact, dsE), Dump(fast, dsF)
	if a != b {
		t.Fatalf("%s: sharing changed the design:\n%s\n--- source:\n%s", name, firstDifference(a, b), src)
	}
	checkKeys(t, name, fast)
	return fast.shared
}

// checkKeys requires the key a node was given when it was copied to be the one
// that working it out from the node gives.
func checkKeys(t testing.TB, name string, d *Design) {
	t.Helper()
	bad := 0
	var keys Keyer
	d.Walk(func(n *Node) bool {
		if n.keyed && n.key != keys.compute(n) {
			if bad++; bad == 1 {
				t.Errorf("%s: %s has the key %q, but its environment gives %q", name, n.Path(), n.key, keys.compute(n))
			}
		}
		return true
	})
}

// TestSharingFeatures covers each thing a shared body must still get right.
func TestSharingFeatures(t *testing.T) {
	cases := []struct {
		name   string
		src    string
		opts   Options
		copied bool // sharing is expected to happen
	}{
		{"plain", `module leaf; endmodule
module top; leaf a(); leaf b(); leaf c(); endmodule`, Options{}, true},
		{"params and localparams", `module leaf #(parameter int W = 4, parameter int D = W * 2)(input logic [W-1:0] a);
  localparam int L = W + D;
  logic [L-1:0] x;
endmodule
module top; logic [7:0] s; leaf #(.W(8)) a(.a(s)); leaf #(.W(8)) b(.a(s)); leaf c(.a(s[3:0])); leaf #(8) d(.a(s)); endmodule`, Options{}, true},
		{"override equal to default is still overridden", `module leaf #(parameter int W = 4)(); endmodule
module top; leaf a(); leaf #(.W(4)) b(); leaf #(.W(4)) c(); leaf d(); endmodule`, Options{}, true},
		{"type parameters", `module leaf #(parameter type T = logic [3:0], parameter int N = 2)(input T a);
  T [N-1:0] v;
endmodule
module top; logic [7:0] s; logic [3:0] q;
  leaf #(.T(logic [7:0])) a(.a(s)); leaf #(.T(logic [7:0])) b(.a(s)); leaf c(.a(q)); leaf #(.T(int)) d(.a(1));
endmodule`, Options{}, true},
		{"untyped parameter takes the type of its override", `module leaf #(parameter P = 1)(); localparam Q = P + 1; endmodule
module top; leaf #(.P(8'd3)) a(); leaf #(.P(8'd3)) b(); leaf #(.P(3)) c(); leaf #(.P(4'd3)) d(); endmodule`, Options{}, true},
		{"struct and array parameters", `package p; typedef struct packed { logic [3:0] a; logic [7:0] b; } cfg_t; endpackage
module leaf #(parameter p::cfg_t C = '{a: 1, b: 2}, parameter int T [3] = '{1,2,3})(); localparam int S = C.a + T[1]; endmodule
module top; leaf a(); leaf #(.C('{a: 1, b: 2})) b(); leaf #(.C('{a: 5, b: 2})) c(); leaf #(.T('{3,2,1})) d(); leaf e(); endmodule`, Options{}, true},
		{"generate for, if and case", `module leaf #(parameter int N = 2)();
  for (genvar i = 0; i < N; i++) begin : g
    if (i % 2 == 0) begin : even leaf2 #(.K(i)) u(); end else begin : odd leaf2 #(.K(i)) u(); end
    case (N) 1: begin : one leaf2 #(.K(1)) u(); end default: begin : many leaf2 #(.K(N)) u(); end endcase
  end
endmodule
module leaf2 #(parameter int K = 0)(); localparam int Z = K * K; endmodule
module top; leaf #(.N(3)) a(); leaf #(.N(3)) b(); leaf #(.N(1)) c(); leaf #(.N(4)) d(); endmodule`, Options{}, true},
		{"nested loops in an outer loop (genvars flow down)", `module leaf #(parameter int N = 2)();
  for (genvar i = 0; i < N; i++) begin : a for (genvar j = 0; j < N; j++) begin : b leaf2 u(); end end
endmodule
module leaf2; endmodule
module mid; for (genvar k = 0; k < 3; k++) begin : outer leaf #(.N(2)) l(); end endmodule
module top; mid m(); mid n(); leaf #(.N(2)) x(); endmodule`, Options{}, true},
		{"instance arrays", `module leaf #(parameter int W = 1)(); endmodule
module top; leaf #(.W(2)) a [3:0](); leaf #(.W(2)) b [2](); leaf c [1:0][1:0](); endmodule`, Options{}, true},
		{"defparam from above", `module leaf #(parameter int W = 1)(); leaf2 u(); endmodule
module leaf2 #(parameter int V = 1)(); endmodule
module top; leaf a(); leaf b(); defparam a.W = 5; defparam b.u.V = 7; endmodule`, Options{}, false},
		{"defparam inside", `module leaf #(parameter int W = 1)(); leaf2 u(); defparam u.V = W + 1; endmodule
module leaf2 #(parameter int V = 1)(); endmodule
module top; leaf #(.W(3)) a(); leaf #(.W(3)) b(); leaf c(); endmodule`, Options{}, true},
		{"bind", `module leaf; endmodule
module mon #(parameter int X = 1)(); endmodule
bind leaf mon #(.X(2)) m();
module top; leaf a(); leaf b(); endmodule`, Options{}, true},
		{"interfaces and modports", `interface bus #(parameter int W = 8)(); logic [W-1:0] d; modport m(input d); endinterface
module cons(bus.m b); endmodule
module top; bus #(.W(4)) i1(); bus #(.W(4)) i2(); cons c1(.b(i1)); cons c2(.b(i2)); cons c3(.b(i1)); endmodule`, Options{}, false},
		{"interface inside a shared module", `interface bus(); logic d; endinterface
module leaf; bus b(); endmodule
module top; leaf a(); leaf c(); endmodule`, Options{}, false},
		{"recursive instantiation", `module r #(parameter int N = 2)(); r #(.N(N)) u(); endmodule
module top; r a(); r b(); endmodule`, Options{}, false},
		{"recursion through another module", `module a #(parameter int N = 1)(); b #(.N(N)) u(); endmodule
module b #(parameter int N = 1)(); a #(.N(N)) u(); endmodule
module top; a x(); b y(); endmodule`, Options{}, false},
		{"unknown modules and parameters", `module leaf #(parameter int W = 1)(); missing m(); endmodule
module top; leaf #(.NOPE(1)) a(); leaf #(.NOPE(1)) b(); leaf #(.W(1)) c(); endmodule`, Options{KeepUnresolved: true}, true},
		{"local parameter override", `module leaf #(parameter int W = 1)(); localparam int L = 2; endmodule
module top; leaf #(.L(3)) a(); leaf #(.L(3)) b(); endmodule`, Options{}, true},
		{"invalid override against none", `module leaf #(parameter int W = 4)(); endmodule
module top; leaf #(.W(nosuch)) a(); leaf b(); leaf #(.W(nosuch)) c(); leaf #(.W()) d(); endmodule`, Options{}, true},
		{"override of the same value and a different type", `module leaf #(parameter P = 1)(); localparam Q = P; endmodule
module top; leaf #(.P(8'd3)) a(); leaf #(.P(bit [7:0]'(3))) b(); leaf #(.P(8'd3)) c(); leaf #(.P(8'sd3)) d(); endmodule`, Options{}, true},
		{"implicit nets made by the body", `module leaf(input logic a); assign n1 = a; for (genvar i = 0; i < 2; i++) begin : g assign n2 = a; assign n1 = a; end endmodule
module top(input logic s); leaf a(.a(s)); leaf b(.a(s)); leaf c(.a(s)); endmodule`, Options{}, true},
		{"deeply nested values that differ only deep down", deepValues(), Options{}, true},
		{"implicit nets and ports", `module leaf(input logic a, output logic y); assign y = a & undeclared_n; endmodule
module top(input logic s); leaf a(.a(s), .y(w1)); leaf b(.a(s), .y(w2)); endmodule`, Options{}, true},
		{"default nettype none", "`default_nettype none\nmodule leaf(input logic a); assign a2 = a; endmodule\nmodule top(input logic s); leaf a(.a(s)); leaf b(.a(s2)); endmodule\n", Options{}, false},
		{"hierarchical and upward names", `module leaf; logic q; assign q = top.x; endmodule
module top; logic x; leaf a(); leaf b(); wire z = a.q; endmodule`, Options{}, true},
		{"elaboration tasks", `module leaf #(parameter int N = 1)(); if (N > 2) $error("too big"); if (N == 2) $warning("two"); endmodule
module top; leaf #(.N(3)) a(); leaf #(.N(3)) b(); leaf #(.N(2)) c(); endmodule`, Options{}, true},
		{"generate limit", `module leaf #(parameter int N = 5)(); for (genvar i = 0; i < N; i++) begin : g end endmodule
module top; leaf #(.N(100)) a(); leaf #(.N(100)) b(); endmodule`, Options{MaxGenerateIters: 10}, false},
		{"program and several tops", `program prog; endprogram
module t1; prog p(); endmodule
module t2; prog p(); prog q(); endmodule`, Options{}, true},
		{"parameter evaluation errors", `module leaf #(parameter int W = 1 / 0, parameter int V = undefined_p)(); endmodule
module top; leaf a(); leaf b(); endmodule`, Options{}, true},
	}
	for _, c := range cases {
		for _, check := range []bool{false, true} {
			o := c.opts
			o.CheckAssignments = check
			copied := compareSharing(t, c.name, c.src, o)
			if c.copied && copied == 0 && !check {
				t.Errorf("%s: expected some bodies to be copied", c.name)
			}
		}
	}
}

// TestSharingLimits runs the same designs with limits low enough to be met in
// the middle of a body, where a copy must stop where building would.
func TestSharingLimits(t *testing.T) {
	src := `module leaf; endmodule
module mid; leaf a(); leaf b(); for (genvar i = 0; i < 3; i++) begin : g leaf u(); end endmodule
module top; mid a(); mid b(); mid c(); endmodule`
	for depth := 1; depth <= 6; depth++ {
		compareSharing(t, "depth", src, Options{MaxDepth: depth})
	}
	for limit := 1; limit <= 60; limit++ {
		compareSharing(t, "instances", src, Options{MaxInstances: limit})
	}
}

// randomDesign writes a hierarchy of modules that instantiate earlier ones with
// parameter values drawn from a few choices, through generate loops, ifs and
// arrays, so that many instances share a definition and values, and many differ.
func randomDesign(rng *rand.Rand) string {
	var b strings.Builder
	n := 3 + rng.Intn(6)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "module m%d #(parameter int A = %d, parameter int B = A + 1, parameter int C = 1)(input logic [A:0] x);\n", i, 1+rng.Intn(3))
		fmt.Fprintf(&b, "  localparam int L = A * 2 + C;\n  logic [L:0] v;\n")
		if i > 0 {
			for k := 0; k < 1+rng.Intn(3); k++ {
				callee := rng.Intn(i)
				ov := func() string {
					switch rng.Intn(5) {
					case 0:
						return ""
					case 1:
						return fmt.Sprintf(" #(.A(%d))", 1+rng.Intn(3))
					case 2:
						return " #(.A(A))"
					case 3:
						return fmt.Sprintf(" #(.A(A), .C(%d))", rng.Intn(3))
					}
					return " #(.B(B))"
				}
				switch rng.Intn(5) {
				case 0:
					fmt.Fprintf(&b, "  m%d%s u%d(.x(x));\n", callee, ov(), k)
				case 1:
					fmt.Fprintf(&b, "  for (genvar g%d = 0; g%d < %d; g%d++) begin : l%d m%d%s u(.x(x)); end\n", k, k, 1+rng.Intn(3), k, k, callee, ov())
				case 2:
					fmt.Fprintf(&b, "  if (A > %d) begin : c%d m%d%s u(.x(x)); end else begin : d%d m%d u(.x(x)); end\n", rng.Intn(3), k, callee, ov(), k, rng.Intn(i))
				case 3:
					fmt.Fprintf(&b, "  m%d%s u%d [%d](.x(x));\n", callee, ov(), k, 1+rng.Intn(3))
				default:
					fmt.Fprintf(&b, "  m%d%s u%d(.x(x)); m%d%s w%d(.x(x));\n", callee, ov(), k, callee, ov(), k)
				}
			}
		}
		b.WriteString("endmodule\n")
	}
	fmt.Fprintf(&b, "module top; logic [7:0] s;\n")
	for k := 0; k < 2+rng.Intn(4); k++ {
		fmt.Fprintf(&b, "  m%d #(.A(%d)) t%d(.x(s));\n", n-1-rng.Intn(min(n, 3)), 1+rng.Intn(3), k)
	}
	b.WriteString("endmodule\n")
	return b.String()
}

// TestSharingRandomHierarchies compares the two ways of building on generated
// designs, some under limits that cut them short.
func TestSharingRandomHierarchies(t *testing.T) {
	copied := 0
	for seed := int64(0); seed < 400; seed++ {
		rng := rand.New(rand.NewSource(seed))
		src := randomDesign(rng)
		opts := Options{CheckAssignments: seed%2 == 0}
		switch seed % 7 {
		case 3:
			opts.MaxDepth = 2 + rng.Intn(4)
		case 5:
			opts.MaxInstances = 10 + rng.Intn(200)
		}
		copied += compareSharing(t, fmt.Sprintf("random-%d", seed), src, opts)
	}
	if copied < 1000 {
		t.Errorf("only %d bodies were copied across the random designs", copied)
	}
	t.Logf("%d bodies copied", copied)
}

// deepValues passes arrays nested deeper than a value is hashed to, that differ
// in their innermost element only: the exact comparison, not the hash, must
// tell the instances apart.
func deepValues() string {
	const depth = 14
	nest := func(inner string) string {
		v := inner
		for i := 0; i < depth; i++ {
			v = "'{" + v + "}"
		}
		return v
	}
	typ := "int"
	for i := 0; i < depth; i++ {
		typ += " [1]"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "module leaf #(parameter %s P = %s)(); endmodule\nmodule top;\n", typ[:3], nest("0"))
	for i, v := range []string{"0", "1", "0", "1", "2"} {
		fmt.Fprintf(&b, "  leaf #(.P(%s)) u%d();\n", nest(v), i)
	}
	b.WriteString("endmodule\n")
	return b.String()
}
