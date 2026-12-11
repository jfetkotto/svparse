// lrm: 7.4.6
// expect: error
// kind: semantic
module m;
  int a [4], b [5];
  bit eq;
  initial eq = (a == b);
endmodule
