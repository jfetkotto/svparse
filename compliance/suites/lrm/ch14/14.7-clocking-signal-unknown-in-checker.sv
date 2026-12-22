// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 11
// A checker declared in a module reaches the module's clocking block by its
// name, and the block has only the signals it declares.
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  checker c1 (logic e);
    logic r;
    always_ff @(posedge clk) r <= cb.nosuch;
  endchecker
  c1 u (a);
endmodule
