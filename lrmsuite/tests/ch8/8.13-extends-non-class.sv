// lrm: 8.13
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef int myint;
  class A extends myint; endclass
endmodule
