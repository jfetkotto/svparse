// lrm: 8.14
// expect: pass
module m;
  class A; int x; function int f(); return 1; endfunction endclass
  class B extends A; int x; function int f(); return 2; endfunction endclass
endmodule
