// lrm: 13.5
// expect: error
// kind: semantic
module m;
  function void f(output int b); b = 1; endfunction
  initial f(5);
endmodule
