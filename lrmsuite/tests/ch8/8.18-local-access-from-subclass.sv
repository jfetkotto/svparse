// lrm: 8.18
// expect: error
// kind: semantic
module m;
  class A; local int l; endclass
  class B extends A; function void f(); l = 1; endfunction endclass
endmodule
