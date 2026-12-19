// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 12
// A checker variable is in scope after its declaration (LRM 6.5): before it,
// cb is still the module's clocking block, which declares no signal x.
typedef struct packed { logic x; logic y; } s_t;
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  checker c1;
    logic r;
    always_ff @(posedge clk) r <= cb.x;
    s_t cb;
    a1: assert property (@(posedge clk) cb.y);
  endchecker
  c1 u ();
endmodule
