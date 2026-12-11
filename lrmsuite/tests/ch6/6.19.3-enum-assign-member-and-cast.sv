// lrm: 6.19.3
// expect: pass
module m;
  typedef enum { A, B } e_t;
  e_t e, f;
  int i;
  initial begin
    e = A;
    e = B;
    f = e;
    e = e_t'(1);
    i = e;
    e = e_t'(i);
    if (e == B) i = 0;
    if (e == 1) i = 0;
  end
endmodule
