// lrm: 6.19 23.10
// expect: error
// kind: semantic
// error-line: 6
// 3 does not fit the 1-bit base the instance gives the enum.
module m #(int W = 2) (input enum logic [W-1:0] {A = 3, B = 0} p);
  localparam int x = A;
endmodule
module top;
  m #(.W(1)) u (.p());
endmodule
