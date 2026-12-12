// lrm: 8.26.7
// expect: pass
// A virtual class may leave interface methods pure.
module m;
  interface class I; pure virtual function void f(); pure virtual function void g(); endclass
  virtual class P implements I;
    virtual function void f(); endfunction
    pure virtual function void g();
  endclass
  class C extends P;
    virtual function void g(); endfunction
  endclass
endmodule
