// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 11
// A clocking block of a generate block is reached by its name there, and has
// only the signals it declares.
module m (input logic clk, input logic a);
  logic r;
  if (1) begin : g
    clocking cb @(posedge clk); input a; endclocking
    initial r = cb.nosuch;
  end
endmodule
