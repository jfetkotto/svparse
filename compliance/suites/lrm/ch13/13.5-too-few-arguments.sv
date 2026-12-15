// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 8
module m;
  function int f(int a, int b); return a; endfunction
  int n;
  initial n = f(1);
endmodule
