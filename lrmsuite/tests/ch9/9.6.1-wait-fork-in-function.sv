// lrm: 9.6.1
// expect: error
// kind: semantic
// error-line: 7
// wait fork blocks, so a function cannot contain it.
module m;
  function void f(); wait fork; endfunction
endmodule
