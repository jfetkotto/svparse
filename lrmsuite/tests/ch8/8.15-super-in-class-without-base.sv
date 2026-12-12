// lrm: 8.15
// expect: error
// kind: semantic
// error-line: 6
module m;
  class A; function void f(); super.f(); endfunction endclass
endmodule
