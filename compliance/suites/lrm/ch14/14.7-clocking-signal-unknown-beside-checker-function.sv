// lrm: 14.7 23.9
// expect: error
// kind: semantic
// error-line: 15
// The variable cb of a function in a checker hides the module's clocking block
// only in that function: elsewhere in the checker, "cb.nosuch" names the
// clocking block, which has no such signal.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  checker c1 (logic e);
    function automatic logic f();
      s_t cb; cb.x = 1'b0; return cb.x;
    endfunction
    logic r; always_ff @(posedge clk) r <= cb.nosuch;
  endchecker
  c1 u1 (a);
endmodule
