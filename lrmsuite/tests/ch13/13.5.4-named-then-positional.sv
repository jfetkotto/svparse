// lrm: 13.5.4
// expect: error
// kind: syntax
// error-line: 8
module m;
  function int f(int a, int b); return a; endfunction
  int n;
  initial n = f(.a(1), 2);
endmodule
