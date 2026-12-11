// lrm: 6.20.2 11.2.1
// expect: error
// kind: semantic
module m;
  int x;
  parameter P = x;
endmodule
