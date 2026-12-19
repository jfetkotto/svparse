// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 10
// The delay of a gate instance is an expression like any other: a clockvar
// named in it is one its clocking block declares.
module m (input logic clk, input logic a);
  wire w;
  clocking cb @(posedge clk); input a; endclocking
  buf #(cb.nosuch) g (w, a);
endmodule
