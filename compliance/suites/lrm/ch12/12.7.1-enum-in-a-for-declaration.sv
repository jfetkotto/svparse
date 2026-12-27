// lrm: 12.7.1 6.19 23.9
// expect: pass
// A loop that declares its variables is a scope, which has the names of an enum
// written in it, so that two loops may use the same.
module top;
  function automatic int f();
    int n = 0;
    for (enum {A = 1, B} s = A; n < 3; s = B) n += s;
    for (enum {A = 5, B} s = A; n < 14; s = B) n += s;
    return n;
  endfunction
  localparam int n = f();
  if (n != 14) $error("n = %0d", n);
endmodule
