// lrm: 18.5.10
// expect: pass
module m;
  class C;
    rand int a;
    static constraint c { a > 0; }
  endclass
  C x;
  initial x.c.constraint_mode(0);
endmodule
