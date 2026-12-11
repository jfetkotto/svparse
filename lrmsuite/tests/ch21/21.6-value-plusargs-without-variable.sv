// lrm: 21.6
// expect: error
// kind: semantic
module m;
  int n;
  initial n = $value$plusargs("x=%d");
endmodule
