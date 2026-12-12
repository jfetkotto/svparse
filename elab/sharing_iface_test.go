package elab

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

const axiLike = `interface axi #(parameter int AW = 32, parameter int DW = 64, parameter type ID_T = logic [3:0])(input logic clk);
  typedef logic [DW-1:0] data_t;
  logic [AW-1:0] addr; data_t data; ID_T id;
  modport master(output addr, output data, input id);
  modport slave(input addr, input data, output id);
endinterface
`

// TestSharingInterfacePorts covers bodies that read, forward and declare
// interfaces: a copy must follow its own connections.
func TestSharingInterfacePorts(t *testing.T) {
	cases := []struct {
		name   string
		src    string
		copied bool
	}{
		{"same parameters", axiLike + `
module leaf(axi.slave s); localparam int W = $bits(s.data); logic [W-1:0] r; endmodule
module top(input logic clk);
  axi #(.DW(32)) a(clk); axi #(.DW(32)) b(clk); axi #(.DW(32)) c(clk);
  leaf l1(.s(a)); leaf l2(.s(b)); leaf l3(.s(c)); leaf l4(.s(a));
endmodule`, true},
		{"different parameters", axiLike + `
module leaf(axi.slave s); localparam int W = $bits(s.data); typedef s.data_t d_t; d_t x; endmodule
module top(input logic clk);
  axi #(.DW(32)) a(clk); axi #(.DW(64)) b(clk); axi #(.DW(32)) c(clk); axi #(.ID_T(int)) d(clk); axi #(.DW(64)) e(clk);
  leaf l1(.s(a)); leaf l2(.s(b)); leaf l3(.s(c)); leaf l4(.s(d)); leaf l5(.s(e)); leaf l6(.s(b));
endmodule`, true},
		{"modports", axiLike + `
module leaf(axi s); endmodule
module top(input logic clk);
  axi a(clk); axi b(clk);
  leaf l1(.s(a.master)); leaf l2(.s(b.master)); leaf l3(.s(a.slave)); leaf l4(.s(b)); leaf l5(.s(a));
endmodule`, true},
		{"forwarded to children", axiLike + `
module inner(axi.slave s); localparam int W = $bits(s.addr); endmodule
module mid(axi.slave s); inner i1(.s(s)); inner i2(.s(s)); endmodule
module top(input logic clk);
  axi #(.AW(16)) a(clk); axi #(.AW(16)) b(clk); axi #(.AW(8)) c(clk);
  mid m1(.s(a)); mid m2(.s(b)); mid m3(.s(c)); mid m4(.s(a));
endmodule`, true},
		{"declared in the body", axiLike + `
module cons(axi.master m); endmodule
module prod(axi.slave s); endmodule
module leaf #(parameter int DW = 8)(input logic clk);
  axi #(.DW(DW)) bus(clk);
  cons c(.m(bus)); prod p(.s(bus));
  for (genvar i = 0; i < 2; i++) begin : g axi #(.DW(DW * 2)) inner(clk); cons c(.m(inner)); end
endmodule
module top(input logic clk); leaf #(.DW(8)) a(clk); leaf #(.DW(8)) b(clk); leaf #(.DW(16)) c(clk); leaf d(clk); endmodule`, true},
		{"array of interface ports", axiLike + `
module leaf(axi.slave s [2]); endmodule
module top(input logic clk);
  axi #(.DW(8)) a [2](clk); axi #(.DW(8)) b [2](clk); axi c [2](clk);
  leaf l1(.s(a)); leaf l2(.s(b)); leaf l3(.s(c)); leaf l4(.s(a));
endmodule`, true},
		{"one interface on two ports, and two", axiLike + `
module leaf(axi.slave s, axi.master m); endmodule
module top(input logic clk);
  axi a(clk); axi b(clk);
  leaf l1(.s(a), .m(a)); leaf l2(.s(b), .m(b)); leaf l3(.s(a), .m(b)); leaf l4(.s(b), .m(a)); leaf l5(.s(a), .m(b));
endmodule`, true},
		{"children chosen by the interface", axiLike + `
module small; endmodule
module big; endmodule
module leaf(axi.slave s); if ($bits(s.data) > 32) begin : g big b(); end else begin : g small b(); end endmodule
module top(input logic clk);
  axi #(.DW(16)) a(clk); axi #(.DW(64)) b(clk); axi #(.DW(16)) c(clk); axi #(.DW(64)) d(clk);
  leaf l1(.s(a)); leaf l2(.s(b)); leaf l3(.s(c)); leaf l4(.s(d));
endmodule`, true},
		{"wrong, missing and unconnected", axiLike + `
interface other(); endinterface
module leaf(axi.slave s); endmodule
module top(input logic clk);
  axi a(clk); other o(); logic w;
  leaf l1(.s(a)); leaf l2(.s(o)); leaf l3(.s(w)); leaf l4(); leaf l5(.s(a)); leaf l6(.s(nosuch));
endmodule`, true},
		{"in a generate loop", axiLike + `
module leaf(axi.slave s); endmodule
module top(input logic clk);
  for (genvar i = 0; i < 4; i++) begin : g
    axi #(.DW(i % 2 == 0 ? 32 : 64)) a(clk);
    leaf l(.s(a));
  end
endmodule`, true},
		{"interface with its own ports in a body", axiLike + `
interface wrap(axi.master m); endinterface
module leaf(axi.slave s); endmodule
module top(input logic clk); axi a(clk); axi b(clk); wrap w1(.m(a)); wrap w2(.m(b)); leaf l1(.s(a)); leaf l2(.s(b)); endmodule`, false},
		{"recursion through an interface port", axiLike + `
module r #(parameter int N = 2)(axi.slave s); r #(.N(N)) u(.s(s)); endmodule
module top(input logic clk); axi a(clk); r x(.s(a)); r y(.s(a)); endmodule`, false},
	}
	for _, c := range cases {
		for _, check := range []bool{false, true} {
			copied := compareSharing(t, c.name, c.src, Options{CheckAssignments: check})
			if c.copied && copied == 0 && !check {
				t.Errorf("%s: expected some bodies to be copied", c.name)
			}
		}
	}
}

// randomInterfaceDesign instantiates modules with interface ports on a few
// interface instances that differ in parameters, with forwarding, array ports,
// bodies that declare interfaces, and a choice of children read from them.
func randomInterfaceDesign(rng *rand.Rand) string {
	var b strings.Builder
	b.WriteString(axiLike)
	n := 2 + rng.Intn(4)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "module m%d #(parameter int P = %d)(axi.slave s, axi.master o);\n", i, rng.Intn(3))
		fmt.Fprintf(&b, "  localparam int W = $bits(s.data) + P;\n  logic [W-1:0] r;\n")
		if i > 0 {
			for k := 0; k < 1+rng.Intn(3); k++ {
				callee := rng.Intn(i)
				pick := func() string { return []string{"s", "o"}[rng.Intn(2)] }
				switch rng.Intn(5) {
				case 0:
					fmt.Fprintf(&b, "  m%d #(.P(P)) u%d(.s(%s), .o(%s));\n", callee, k, pick(), pick())
				case 1:
					fmt.Fprintf(&b, "  axi #(.DW(%d)) x%d(1'b0); m%d u%d(.s(x%d), .o(%s));\n", 8<<rng.Intn(3), k, callee, k, k, pick())
				case 2:
					fmt.Fprintf(&b, "  for (genvar g%d = 0; g%d < %d; g%d++) begin : l%d m%d #(.P(%d)) u(.s(%s), .o(%s)); end\n", k, k, 1+rng.Intn(3), k, k, callee, rng.Intn(2), pick(), pick())
				case 3:
					fmt.Fprintf(&b, "  if ($bits(s.data) > 16) begin : c%d m%d u(.s(s), .o(o)); end else begin : d%d m%d u(.s(o), .o(s)); end\n", k, callee, k, rng.Intn(i))
				default:
					fmt.Fprintf(&b, "  m%d u%d(.s(%s.slave), .o(%s.master));\n", callee, k, pick(), pick())
				}
			}
		}
		b.WriteString("endmodule\n")
	}
	b.WriteString("module top(input logic clk);\n")
	nb := 2 + rng.Intn(3)
	for k := 0; k < nb; k++ {
		fmt.Fprintf(&b, "  axi #(.DW(%d)) b%d(clk);\n", 8<<rng.Intn(3), k)
	}
	for k := 0; k < 3+rng.Intn(5); k++ {
		fmt.Fprintf(&b, "  m%d #(.P(%d)) t%d(.s(b%d), .o(b%d));\n", n-1-rng.Intn(min(n, 2)), rng.Intn(2), k, rng.Intn(nb), rng.Intn(nb))
	}
	b.WriteString("endmodule\n")
	return b.String()
}

func TestSharingRandomInterfaceDesigns(t *testing.T) {
	copied := 0
	for seed := int64(0); seed < 300; seed++ {
		rng := rand.New(rand.NewSource(seed))
		opts := Options{CheckAssignments: seed%2 == 0}
		switch seed % 7 {
		case 3:
			opts.MaxDepth = 2 + rng.Intn(4)
		case 5:
			opts.MaxInstances = 10 + rng.Intn(200)
		}
		copied += compareSharing(t, fmt.Sprintf("iface-random-%d", seed), randomInterfaceDesign(rng), opts)
	}
	if copied < 500 {
		t.Errorf("only %d bodies were copied across the random designs", copied)
	}
	t.Logf("%d bodies copied", copied)
}
