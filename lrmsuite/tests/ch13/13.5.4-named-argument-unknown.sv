// lrm: 13.5.4
// expect: error
// kind: semantic
// error-line: 8
module m;
  function int f(int a); return a; endfunction
  int n;
  initial n = f(.z(1));
endmodule
