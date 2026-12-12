// lrm: 13.4.2
// expect: pass
module m;
  function automatic int fact(int n);
    if (n <= 1) return 1;
    return n * fact(n - 1);
  endfunction
  int r;
  initial r = fact(5);
endmodule
