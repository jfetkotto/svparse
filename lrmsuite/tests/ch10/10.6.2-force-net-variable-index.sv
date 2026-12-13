// lrm: 10.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  wire [3:0] w; int i;
  initial force w[i] = 1;
endmodule
