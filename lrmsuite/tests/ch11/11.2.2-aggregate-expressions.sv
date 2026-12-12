// lrm: 11.2.2
// expect: pass
// A whole unpacked struct or array can be an operand of assignment and
// equality, but not of arithmetic.
module m;
  typedef struct { int a; int b; } s_t;
  s_t x, y;
  int p [2], q [2];
  bit r;
  initial begin
    x = y;
    r = (x == y);
    r = (p == q);
    r = (p != q);
    x = r ? x : y;
  end
endmodule
