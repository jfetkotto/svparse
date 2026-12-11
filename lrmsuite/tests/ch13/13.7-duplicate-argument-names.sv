// lrm: 13.7
// expect: error
// kind: semantic
module m;
  function int f(int a, int a); return a; endfunction
endmodule
