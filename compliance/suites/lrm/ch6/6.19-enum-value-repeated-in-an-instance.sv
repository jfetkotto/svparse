// lrm: 6.19 23.10
// expect: error
// kind: semantic
// error-line: 6
// The instance gives P the value of R, which the default does not.
module m #(int n = 5) (input enum {P = n, R = 1} e);
  localparam int x = P;
endmodule
module top;
  m #(.n(1)) u (.e());
endmodule
