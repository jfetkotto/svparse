// lrm: 13.4.1
// expect: error
// kind: semantic
// error-line: 8
module m;
  function void f(); endfunction
  int n;
  initial n = f();
endmodule
