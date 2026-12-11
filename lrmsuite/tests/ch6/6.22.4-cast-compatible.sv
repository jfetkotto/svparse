// lrm: 6.22.4
// expect: pass
module m;
  typedef enum { A, B } e_t;
  e_t e; int i = 1; real r;
  initial begin
    e = e_t'(i);
    i = int'(r);
  end
endmodule
