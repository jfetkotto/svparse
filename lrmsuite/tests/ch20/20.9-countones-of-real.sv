// lrm: 20.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  real r;
  int n;
  initial n = $countones(r);
endmodule
