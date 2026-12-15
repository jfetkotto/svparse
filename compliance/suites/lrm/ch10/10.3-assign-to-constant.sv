// lrm: 10.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  parameter P = 1;
  assign P = 2;
endmodule
