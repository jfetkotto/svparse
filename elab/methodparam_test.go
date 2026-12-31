package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A method's local parameter must be constant even if it is never read
// (LRM 6.20.4). Its initializer belongs to the specialization (LRM 8.25).
func TestMethodLocalParameter(t *testing.T) {
	const src = `module top;
  class C #(int Bad = 1);
    logic [4:0] prop;
    static logic [4:0] shared;
    extern function int f();
    task t();
      begin : blk
        localparam int N = $random();
      end
    endtask
  endclass
  function int C::f();
    localparam int M = $size(this.prop);
    localparam int S = $size(shared);
    localparam int P = Bad ? $random() : 4;
    return M+S+P;
  endfunction
  C #(0) obj;
  initial begin obj = new(); obj.t(); $display("%d", obj.f()); end
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 2 {
		t.Fatalf("want two nonconstant initializers, got %v", ds)
	}
	want := map[int]string{8: "11.2.1", 13: "20.7"}
	for _, d := range ds {
		line := d.Range.Line + 1
		if d.Code != diag.CodeNotConstant || want[line] != d.Clause {
			t.Errorf("unexpected diagnostic: %v", d)
		}
		delete(want, line)
	}
}
