// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  function void f(output int b); b = 1; endfunction
  initial f(5);
endmodule
