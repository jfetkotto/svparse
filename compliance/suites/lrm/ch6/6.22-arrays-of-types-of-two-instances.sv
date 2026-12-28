// lrm: 7.6, 6.22
// expect: error
// kind: semantic
// error-line: 12
module a;
  typedef enum {A, B} state_t;
  state_t e [2];
endmodule
module m;
  a u (), w ();
  initial begin
    u.e = w.e;
  end
endmodule
