package elab

import (
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A virtual interface written with "#(...)" gives its members the types those
// values make (LRM 25.9), from a class's parameters too. The lines are those
// slang reports.
func TestVirtualInterfaceParameters(t *testing.T) {
	src := `interface bus #(parameter int unsigned UW = 0, parameter type T = logic) (input logic clk);
  typedef logic [UW-1:0] user_t;
  user_t w_user;
  T tv;
endinterface
typedef enum {A, B} e_t;
class drv #(parameter int unsigned UW = 1);
  virtual bus #(.UW(UW), .T(e_t)) axi;
  function void reset();
    axi.w_user <= '0;
    axi.tv = 1;
    axi.tv = B;
  endfunction
endclass
module top;
  virtual bus #(8) v8;
  virtual bus #(.T(e_t)) ve;
  drv #(.UW(4)) d;
  initial begin
    v8.tv = 1'b1;
    ve.tv = 1;
  end
endmodule
`
	if got, want := errorLines(t, src), []int{11, 21}; !slices.Equal(got, want) {
		t.Errorf("errors on lines %v, want %v", got, want)
	}

	// The width a parameter gives a member's typedef reaches the member.
	c := compile(t, map[string]string{"t.sv": src})
	m := c.Model()
	top, _ := c.Lookup("top")
	ts, _ := m.DefinitionScope(top)
	be, ds := m.Query(ts, &ast.MemberSelect{X: &ast.Ident{Name: "v8"}, Member: "w_user"})
	if w, _ := sema.Bits(be.Type()); len(ds) != 0 || w != 8 {
		t.Errorf("v8.w_user: %d bits (%v), want 8", w, ds)
	}
}

// A virtual interface holds only an instance whose parameters have the values
// of its type (LRM 25.9); the lines are those slang reports. An interface
// port's type does not say what is connected, and an override that cannot be
// worked out is not compared.
func TestVirtualInterfaceAssignmentParameters(t *testing.T) {
	src := `interface ifc #(parameter int W = 8, parameter type T = logic);
  logic [W-1:0] d;
  T t;
endinterface
module top;
  ifc #(.W(4)) i4();
  ifc i8();
  ifc #(.T(int)) it();
  ifc #(.W(2*2)) i4b();
  virtual ifc #(.W(4)) v4;
  virtual ifc v8;
  virtual ifc #(.W(8), .T(logic)) v8b;
  virtual ifc #(.T(int)) vt;
  initial begin
    v4 = i4;
    v4 = i8;
    v8 = i8;
    v8 = i4;
    v8b = i8;
    vt = it;
    vt = i8;
    v4 = i4b;
    v4 = v8;
    v8 = v8b;
  end
  sub #(4) s4(i4);
  sub #(8) s8(i8);
  if (1) begin : g
    ifc #(.W(16)) i16();
    initial v4 = i16;
  end
endmodule
module sub #(parameter int P = 1) (ifc p);
  ifc #(.W(P)) mine();
  virtual ifc #(.W(P)) vp;
  virtual ifc #(.W(unknown_fn())) vu;
  initial begin
    vp = p;
    vp = mine;
    vu = mine;
  end
endmodule
`
	if got, want := errorLines(t, src), []int{16, 18, 21, 23, 30}; !slices.Equal(got, want) {
		t.Errorf("errors on lines %v, want %v", got, want)
	}
}
