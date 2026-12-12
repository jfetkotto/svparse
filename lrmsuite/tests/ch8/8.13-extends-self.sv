// lrm: 8.13
// expect: error
// kind: semantic
// error-line: 6
module m;
  class A extends A; endclass
endmodule
