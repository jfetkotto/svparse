// lrm: 8.21
// expect: error
// kind: semantic
// error-line: 6
module m;
  class A; pure virtual function void f(); endclass
endmodule
