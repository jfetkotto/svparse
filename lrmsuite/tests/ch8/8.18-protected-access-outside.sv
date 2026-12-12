// lrm: 8.18
// expect: error
// kind: semantic
// error-line: 8
module m;
  class A; protected int p; endclass
  A a;
  initial a.p = 1;
endmodule
