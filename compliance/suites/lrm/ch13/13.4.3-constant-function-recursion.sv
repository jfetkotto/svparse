// lrm: 13.4.3
// expect: pass
module m;
  function automatic int fib(int n);
    return n < 2 ? n : fib(n - 1) + fib(n - 2);
  endfunction
  localparam int F = fib(10);
  if (F != 55) $error("fib %0d", F);
endmodule
