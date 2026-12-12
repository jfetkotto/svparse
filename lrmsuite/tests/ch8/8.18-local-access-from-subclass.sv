// lrm: 8.18
// expect: error
// kind: semantic
// error-line: 7
module m;
  class A; local int l; endclass
  class B extends A; function void f(); l = 1; endfunction endclass
endmodule
