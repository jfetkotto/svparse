// lrm: 6.22.3
// expect: pass
// Integral types are assignment compatible, and so are a real and an
// integer; an enum converts to an integer without a cast.
module m;
  typedef enum { A, B } e_t;
  byte b; int i; longint l; logic [3:0] v; real r; shortreal s; e_t e;
  initial begin
    i = b; l = i; b = l; v = i; i = v;
    r = i; i = r; s = r; r = s;
    i = e;
  end
endmodule
