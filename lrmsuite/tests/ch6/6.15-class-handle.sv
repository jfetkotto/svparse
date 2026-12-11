// lrm: 6.15 8.4
// expect: pass
module m;
  class C; int x; endclass
  C a, b;
  initial begin
    a = new;
    b = a;
    a.x = 1;
    if (b.x != 1) $error("same object");
    a = null;
    if (a != null) $error("null");
  end
endmodule
