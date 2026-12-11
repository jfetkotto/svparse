// lrm: 7.3
// expect: pass
// An unpacked union holds one member at a time.
module m;
  typedef union { int i; real r; string s; } u_t;
  u_t u;
  initial begin
    u.i = 1;
    u.r = 2.5;
    u.s = "x";
  end
endmodule
