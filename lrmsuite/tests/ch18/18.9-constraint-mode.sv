// lrm: 18.9
// expect: pass
module m;
  class C; rand int a; constraint c1 { a > 0; } constraint c2 { a < 5; } endclass
  C c;
  int n;
  initial begin
    c = new;
    c.constraint_mode(0);
    c.constraint_mode(1);
    c.c1.constraint_mode(0);
    n = c.c1.constraint_mode();
  end
endmodule
