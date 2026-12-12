// lrm: 13.4
// expect: error
// kind: semantic
// error-line: 6
module m;
  function int f(); #1; return 0; endfunction
endmodule
