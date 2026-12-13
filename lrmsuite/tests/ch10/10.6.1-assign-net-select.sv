// lrm: 10.6.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  wire [3:0] w;
  initial assign w[0] = 1;
endmodule
