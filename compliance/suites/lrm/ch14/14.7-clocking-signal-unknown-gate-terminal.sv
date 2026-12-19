// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 10
// A gate terminal is an expression like any other: a clockvar named in it is
// one its clocking block declares.
module m (input logic clk, input logic a);
  wire w;
  clocking cb @(posedge clk); input a; endclocking
  and g (w, cb.nosuch, a);
endmodule
