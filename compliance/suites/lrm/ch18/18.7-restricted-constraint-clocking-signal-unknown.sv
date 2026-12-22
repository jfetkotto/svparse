// lrm: 18.7 14.7
// expect: error
// kind: semantic
// error-line: 15
// In a restricted constraint block only the listed names resolve into the
// object's class: cb is the module's clocking block, though the class has a
// property cb, and the block has no signal nosuch.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  class C; rand int y; s_t cb; endclass
  C c;
  int ok;
  initial begin
    c = new; ok = c.randomize() with (y) { y == cb.nosuch; };
  end
endmodule
