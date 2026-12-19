// lrm: 14.7 7.12
// expect: pass
// The iterator an array locator method names hides the module's clocking block
// in its with clause.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  s_t q[$], r[$];
  logic v;
  initial begin
    r = q.find(cb) with (cb.x == 1'b1);
    v = cb.a;
  end
endmodule
