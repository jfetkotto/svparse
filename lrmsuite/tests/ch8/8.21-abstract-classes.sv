// lrm: 8.21
// expect: pass
module m;
  virtual class A;
    pure virtual function int f();
    pure virtual task t(int x);
    function int g(); return 1; endfunction
  endclass
  class B extends A;
    virtual function int f(); return 2; endfunction
    virtual task t(int x); endtask
  endclass
  A a; B b;
  initial begin b = new; a = b; end
endmodule
