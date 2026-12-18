// lrm: 7.4.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  localparam int N = -2;
  int a [N];
endmodule
