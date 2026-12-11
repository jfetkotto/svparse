// lrm: 8.26.2
// expect: error
// kind: semantic
module m;
  class A; endclass
  interface class I extends A; endclass
endmodule
