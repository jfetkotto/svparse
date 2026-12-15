// lrm: 8.18
// expect: pass
module m;
  class A;
    local int l;
    protected int p;
    int pub;
    function int get(); return l + p; endfunction
  endclass
  class B extends A;
    function int f(); return p + pub; endfunction
  endclass
  A a;
  initial begin a = new; a.pub = 1; end
endmodule
