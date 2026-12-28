// lrm: 6.19.3, 6.22
// expect: error
// kind: semantic
// error-line: 13
module a;
  typedef enum {A, B} state_t;
  state_t e;
endmodule
module m;
  a u [2] ();
  initial begin
    u[0].e = u[0].e;
    u[0].e = u[1].e;
  end
endmodule
