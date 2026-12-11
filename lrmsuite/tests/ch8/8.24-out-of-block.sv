// lrm: 8.24
// expect: pass
module m;
  class C;
    int x;
    extern function int f(int a);
    extern task t();
    extern static function int s();
    extern virtual function void v();
    extern function new(int a);
  endclass
  function int C::f(int a); return a + x; endfunction
  task C::t(); x = 1; endtask
  function int C::s(); return 0; endfunction
  function void C::v(); endfunction
  function C::new(int a); x = a; endfunction
endmodule
