// lrm: 13.3
// expect: error
// kind: syntax
module m;
  task t;
    function int f(); return 1; endfunction
  endtask
endmodule
