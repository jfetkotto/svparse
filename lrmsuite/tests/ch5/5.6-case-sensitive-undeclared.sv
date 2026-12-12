// lrm: 5.6
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic abc;
  initial ABC = 1'b0;
endmodule
