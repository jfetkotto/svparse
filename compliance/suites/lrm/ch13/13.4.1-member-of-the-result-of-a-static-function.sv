// lrm: 13.4.1 13.4.2 9.2.2.2
// expect: error
// kind: semantic
// error-line: 16
// f.r is a member of the variable f that the function declares, which its calls
// share.
module top;
  typedef struct packed { logic r, s; } st;
  logic a;
  st b, c;
  function st f(logic a);
    f.r = a;
    f.s = !a;
  endfunction
  always_comb b = f(a);
  always_comb c = f(b.r);
endmodule
