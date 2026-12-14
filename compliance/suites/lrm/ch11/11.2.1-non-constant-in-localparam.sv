// lrm: 11.2.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  int v;
  localparam int A = v + 1;
endmodule
