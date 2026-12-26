// lrm: 13.4 6.19 23.9
// expect: pass
// The names of an enum argument are declared in the function; those of the
// return type, written before the name whose scope begins there, around it.
module top;
  function automatic enum {R0 = 4, R1} f(enum {A = 2, B} x = B, int k = B);
    if (x == B && k == 3) return R1;
    return R0;
  endfunction
  function automatic int g(enum {A = 8, B} x = A);
    return B + x;
  endfunction
  localparam int r = R1, s = g(), t = f();
  if (r != 5) $error("R1 = %0d", r);
  if (s != 17) $error("s = %0d", s);
  if (t != 5) $error("t = %0d", t);
endmodule
