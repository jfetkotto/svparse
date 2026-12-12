// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 9
module m;
  function int f(string a); return 0; endfunction
  struct { int a; } s;
  int n;
  initial n = f(s);
endmodule
