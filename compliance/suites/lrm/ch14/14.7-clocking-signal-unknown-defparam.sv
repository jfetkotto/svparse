// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 10
// The value of a defparam is an expression like any other: a clockvar named in
// it is one its clocking block declares.
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  sub u (.x(a));
  defparam u.P = cb.nosuch;
endmodule
module sub #(parameter P = 1) (input logic x);
endmodule
