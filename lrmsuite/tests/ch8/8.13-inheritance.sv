// lrm: 8.13
// expect: pass
module m;
  class A; int x; function int f(); return x; endfunction endclass
  class B extends A; int y; endclass
  class C extends B; endclass
  C c;
  A a;
  int n;
  initial begin
    c = new; c.x = 1; c.y = 2; n = c.f();
    a = c;
  end
endmodule
