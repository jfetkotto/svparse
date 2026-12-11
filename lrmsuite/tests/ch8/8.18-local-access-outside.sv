// lrm: 8.18
// expect: error
// kind: semantic
module m;
  class A; local int l; endclass
  A a;
  initial a.l = 1;
endmodule
