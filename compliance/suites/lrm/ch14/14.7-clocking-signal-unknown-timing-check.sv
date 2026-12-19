// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 10
// An argument of a timing check is an expression like any other: a clockvar
// named in it is one its clocking block declares.
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  specify
    $setup(cb.nosuch, posedge clk, 1);
  endspecify
endmodule
