// lrm: 13.5.1
// expect: pass
// An input argument is a copy, so assigning it in the subroutine is legal.
module m;
  function int f(int a); a = a + 1; return a; endfunction
endmodule
