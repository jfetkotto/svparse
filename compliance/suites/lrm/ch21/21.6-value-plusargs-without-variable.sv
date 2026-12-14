// lrm: 21.6
// expect: error
// kind: semantic
// error-line: 7
module m;
  int n;
  initial n = $value$plusargs("x=%d");
endmodule
