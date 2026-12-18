// lrm: 9.4.1
// expect: pass
// A negative delay is not a syntax error; it is treated as a large unsigned
// value at run time.
module m;
  int x;
  initial #(-1) x = 1;
endmodule
