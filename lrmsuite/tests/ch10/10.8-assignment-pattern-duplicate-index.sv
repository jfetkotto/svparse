// lrm: 10.9.1
// expect: error
// kind: semantic
module m;
  int a [3] = '{0: 1, 0: 2, default: 0};
endmodule
