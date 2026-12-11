// lrm: 6.19.4
// expect: pass
// An enum used in an expression is its base type, an integral value.
module m;
  typedef enum { A, B, C } e_t;
  e_t e = B;
  int i;
  initial begin
    i = e + 1;
    i = e * 2;
    if (e < C) i = 0;
    i = {e, e};
    i = e << 1;
  end
endmodule
