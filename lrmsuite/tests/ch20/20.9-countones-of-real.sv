// lrm: 20.9
// expect: error
// kind: semantic
module m;
  real r;
  int n;
  initial n = $countones(r);
endmodule
