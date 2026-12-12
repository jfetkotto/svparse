// lrm: 8.20 8.22
// expect: pass
module m;
  class A;
    virtual function int f(); return 1; endfunction
    virtual task t(); endtask
  endclass
  class B extends A;
    virtual function int f(); return 2; endfunction
    function int g(); return 3; endfunction
  endclass
  A a; B b;
  int n;
  initial begin b = new; a = b; n = a.f(); end
endmodule
