// lrm: 8.17
// expect: pass
module m;
  class A; function new(int a = 1); endfunction endclass
  class B extends A; function new(); endfunction endclass
  class C extends A; function new(); super.new(5); endfunction endclass
  class D extends A(7); endclass
endmodule
