// lrm: 18.7.1 14.7
// expect: error
// kind: semantic
// error-line: 16
// local:: in the constraints of randomize() with names cb of the scope of the
// call, the module's clocking block, though the class declares a cb: the
// clocking block has no signal nosuch.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  class C; rand s_t cb; endclass
  C c;
  logic ok;
  initial begin
    c = new;
    ok = c.randomize() with { cb.x == local::cb.nosuch; };
  end
endmodule
