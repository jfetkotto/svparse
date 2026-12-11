// lrm: 8.20
// expect: error
// kind: semantic
module m;
  class A; virtual function void f(int a); endfunction endclass
  class B extends A; virtual function void f(); endfunction endclass
endmodule
