// lrm: 6.19.5 6.19.5.1 6.19.5.2 6.19.5.3 6.19.5.4 6.19.5.5 6.19.5.6
// expect: pass
module m;
  typedef enum { A, B, C, D } e_t;
  e_t e = B, f;
  int n;
  string s;
  initial begin
    f = e.first();
    f = e.last();
    f = e.next();
    f = e.next(2);
    f = e.prev();
    f = e.prev(3);
    n = e.num();
    s = e.name();
  end
endmodule
