// lrm: 6.20.1 11.2.1
// expect: error
// kind: semantic
// error-line: 11
// A module with a parameter that has no default is not instantiated implicitly,
// but what it contains is still checked: a generate condition shall be constant.
module lib #(parameter int W);
  localparam int L = W + 1;
  logic [W-1:0] x;
  int j = 1;
  if (j != 10) begin : blk
  end
endmodule
module top;
endmodule
