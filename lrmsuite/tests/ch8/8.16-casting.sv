// lrm: 8.16 6.24.2
// expect: pass
module m;
  class A; endclass
  class B extends A; endclass
  A a; B b, c;
  initial begin
    b = new;
    a = b;
    if (!$cast(c, a)) $display("no");
    $cast(c, a);
  end
endmodule
