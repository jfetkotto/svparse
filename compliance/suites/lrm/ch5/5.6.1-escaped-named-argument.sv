// lrm: 5.6.1 13.5.4
// expect: pass
// An argument is bound by name whichever of the formal and the actual is
// escaped.
module m;
  function int f(int \a , int b); return a - \b ; endfunction
  if (f(.a(5), .\b (2)) != 3 || f(.\a (7), .b(1)) != 6) $error("named arguments");
endmodule
