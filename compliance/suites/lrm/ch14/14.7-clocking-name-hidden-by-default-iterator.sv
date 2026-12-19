// lrm: 14.7 7.12
// expect: pass
// The iterator of an array locator method that names none is item, and it
// hides a clocking block named item in the with clause, its index method
// included.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking item @(posedge clk); input a; endclocking
  s_t q[$];
  int r[$];
  logic v;
  initial begin
    r = q.find_index with (item.index > 0 && item.x);
    v = item.a;
  end
endmodule
