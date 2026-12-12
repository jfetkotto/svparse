// lrm: 13.7
// expect: error
// kind: semantic
// error-line: 6
module m;
  function int f(int a, int a); return a; endfunction
endmodule
