// lrm: 13.5.4
// expect: error
// kind: semantic
// error-line: 8
module m;
  function int f(int a, int b); return a; endfunction
  int n;
  initial n = f(1, .a(2));
endmodule
