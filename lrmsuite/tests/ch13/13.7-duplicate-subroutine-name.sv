// lrm: 13.7 3.13
// expect: error
// kind: semantic
// error-line: 7
module m;
  function int f(); return 1; endfunction
  task f; endtask
endmodule
