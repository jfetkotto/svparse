// lrm: 13.5.2, 6.22.2
// expect: error
// kind: semantic
// error-line: 15
module a;
  typedef enum {A, B} state_t;
  state_t e;
  function automatic void f(ref state_t z);
  endfunction
endmodule
module m;
  a u (), w ();
  initial begin
    u.f(m.u.e);
    u.f(w.e);
  end
endmodule
