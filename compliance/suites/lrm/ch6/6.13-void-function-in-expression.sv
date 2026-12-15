// lrm: 6.13 13.4
// expect: error
// kind: semantic
// error-line: 9
module m;
  int x;
  function void f();
  endfunction
  initial x = f();
endmodule
