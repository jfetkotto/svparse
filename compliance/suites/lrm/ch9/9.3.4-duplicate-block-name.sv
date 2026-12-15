// lrm: 9.3.4 3.13
// expect: error
// kind: semantic
// error-line: 7
module m;
  initial begin : a end
  initial begin : a end
endmodule
