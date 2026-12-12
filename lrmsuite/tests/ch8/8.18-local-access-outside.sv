// lrm: 8.18
// expect: error
// kind: semantic
// error-line: 8
module m;
  class A; local int l; endclass
  A a;
  initial a.l = 1;
endmodule
