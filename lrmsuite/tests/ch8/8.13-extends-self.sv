// lrm: 8.13
// expect: error
// kind: semantic
module m;
  class A extends A; endclass
endmodule
