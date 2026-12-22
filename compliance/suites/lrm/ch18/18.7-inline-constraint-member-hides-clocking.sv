// lrm: 18.7 14.7
// expect: pass
// A name in the constraints of randomize() with is looked up in the object's
// class first: the property cb hides the clocking block of the module.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  class C;
    rand s_t cb;
  endclass
  C c;
  logic ok;
  initial begin
    c = new;
    ok = c.randomize() with { cb.x == 1'b1; };
    ok = cb.a;
  end
endmodule
