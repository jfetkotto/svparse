// lrm: 13.3
// expect: error
// kind: syntax
// error-line: 7
module m;
  task t;
    function int f(); return 1; endfunction
  endtask
endmodule
