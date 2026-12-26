// lrm: 8.25
// expect: pass
//
// Each list gives every parameter without a default one value of its kind.
package pk;
  class C #(int p, type T = int, int r = p + 1);
    localparam int q = p + r;
    typedef T t;
    static function int f(); return q; endfunction
  endclass
endpackage
module m #(int W = 4);
  import pk::*;
  localparam int a = C#(1)::q, b = C#(.p(2), .T(byte))::q, c = pk::C#(W, logic, W)::q;
  localparam int d = C#(.r(C#(3)::f()), .p($clog2(W)), .T())::q;
  C#(5, C#(6)::t)::t x;
  for (genvar g = 0; g < 2; g++) begin : gen
    int y = C#(g)::q;
  end
  initial begin
    x = C#($bits(x))::f();
  end
endmodule
