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
