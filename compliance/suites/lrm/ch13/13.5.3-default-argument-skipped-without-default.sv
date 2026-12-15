// lrm: 13.5.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  function int f(int a, int b = 1); return a; endfunction
  int n;
  initial n = f();
endmodule
