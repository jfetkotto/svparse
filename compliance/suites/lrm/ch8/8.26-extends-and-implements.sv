// lrm: 8.26.2
// expect: pass
module m;
  interface class I; pure virtual function void f(); endclass
  class A; endclass
  class B extends A implements I;
    virtual function void f(); endfunction
  endclass
endmodule
