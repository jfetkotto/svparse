// lrm: 8.15 8.17
// expect: pass
module m;
  class A;
    int x;
    function new(int v); x = v; endfunction
    virtual function int f(); return x; endfunction
  endclass
  class B extends A;
    function new(int v); super.new(v + 1); endfunction
    virtual function int f(); return super.f() + 1; endfunction
  endclass
endmodule
