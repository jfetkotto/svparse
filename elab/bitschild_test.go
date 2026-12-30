package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

func TestBitsOfDirectChild(t *testing.T) {
	d := mustElab(t, `
module leaf #(parameter int W = 2, parameter type T = logic [W-1:0]);
  T data;
endmodule
module top;
  localparam int N = $bits(first.data);
  leaf #(5) first();
  leaf #(.W(N+2)) second();
  leaf #(.T(logic [11:0])) typed();
  defparam first.W = 7;
  if (N == 7 && $bits(second.data) == 9 && $bits((typed.data)) == 12)
    begin : correct end
  else begin : wrong end
endmodule
`, Options{CheckAssignments: true})
	if d.Find("top.correct") == nil || d.Find("top.wrong") != nil {
		t.Fatalf("incorrect widths:\n%s", tree(d))
	}
}

func TestBitsOfDirectChildCycle(t *testing.T) {
	d, ds := elaborate(t, `
module leaf #(parameter int W = 2);
  logic [W-1:0] data;
endmodule
module top;
  localparam int N = $bits(u.data);
  leaf #(N) u();
  if (N == 2) begin : used_default end
endmodule
`, Options{})
	if d.Find("top.used_default") != nil {
		t.Fatal("cyclic override was replaced with a default")
	}
	for _, d := range ds {
		if d.Code == diag.CodeNotConstant || d.Code == diag.CodeCircularParameter {
			return
		}
	}
	t.Fatalf("missing circular width diagnostic: %v", ds)
}

func TestBitsOfRecursiveChildMember(t *testing.T) {
	_, ds := elaborate(t, `
module a;
  b u();
  localparam int N = $bits(u.data);
  logic [N-1:0] data;
endmodule
module b;
  a u();
  logic [$bits(u.data)-1:0] data;
endmodule
`, Options{Tops: []string{"a"}})
	if len(ds) == 0 {
		t.Fatal("recursive hierarchy was accepted")
	}
}

func TestBitsOfFiniteRecursiveChild(t *testing.T) {
	d := mustElab(t, `
module a #(parameter int W = 2);
  logic [W-1:0] data;
  if (W > 2) begin : g b u(); end
endmodule
module b;
  a u();
  localparam int N = $bits(u.data);
  if (N == 2) begin : good end
  else begin : bad end
endmodule
module top;
  a #(5) u();
endmodule
`, Options{})
	if d.Find("top.u.g.u.good") == nil || d.Find("top.u.g.u.bad") != nil {
		t.Fatalf("finite recursion used the wrong width:\n%s", tree(d))
	}
}

func TestBitsOfDirectChildIncremental(t *testing.T) {
	ed := newEditor(map[string]string{
		"top.sv": `module top;
  holder a(), b();
endmodule
module holder;
  leaf #(5) u();
  if ($bits(u.data) == 5) begin : five end
  else begin : six end
endmodule`,
	})
	for _, step := range []struct{ leaf, block string }{
		{"module leaf #(parameter W=2); logic [W-1:0] data; endmodule", "five"},
		{"module leaf #(parameter W=2); logic [W:0] data; endmodule", "six"},
	} {
		ed.srcs["leaf.sv"] = step.leaf
		inc, ids, clean, cds := ed.elaborate(Options{})
		if len(ids) != 0 || len(cds) != 0 || Dump(inc, ids) != Dump(clean, cds) {
			t.Fatalf("incremental and clean differ or report diagnostics:\n%s\n%s", Dump(inc, ids), Dump(clean, cds))
		}
		for _, holder := range []string{"a", "b"} {
			if inc.Find("top."+holder+"."+step.block) == nil {
				t.Fatalf("stale width after editing child:\n%s", tree(inc))
			}
		}
	}
}
