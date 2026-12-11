// lrm: 7.6
// expect: error
// kind: semantic
module m;
  int a [3], b [4];
  initial a = b;
endmodule
