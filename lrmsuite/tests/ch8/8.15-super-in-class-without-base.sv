// lrm: 8.15
// expect: error
// kind: semantic
module m;
  class A; function void f(); super.f(); endfunction endclass
endmodule
