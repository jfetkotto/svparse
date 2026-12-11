// lrm: 8.4
// expect: pass
// A null handle is a run time matter: dereferencing it is not a compile error.
module m;
  class C; int x; endclass
  C c;
  initial c.x = 1;
endmodule
