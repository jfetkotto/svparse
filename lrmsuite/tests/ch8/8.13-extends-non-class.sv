// lrm: 8.13
// expect: error
// kind: semantic
module m;
  typedef int myint;
  class A extends myint; endclass
endmodule
