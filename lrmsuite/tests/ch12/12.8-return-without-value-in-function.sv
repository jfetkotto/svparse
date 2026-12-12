// lrm: 12.8 13.4.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  function int f(); return; endfunction
endmodule
