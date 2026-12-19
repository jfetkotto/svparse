// lrm: 14.7 23.9
// expect: pass
// A class property named like the clocking block of the module around the
// class hides it in the class's methods, and in those of a class extending it.
module m (input logic clk, input logic a);
  typedef struct { logic x; logic y; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  class C;
    s_t cb;
    function void g; cb.x = 1'b1; r = cb.y; endfunction
  endclass
  class D extends C;
    function void h; cb.y = 1'b0; endfunction
  endclass
  D d;
  initial begin
    d = new;
    d.g();
    d.h();
    r = cb.a;
  end
endmodule
