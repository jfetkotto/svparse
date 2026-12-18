// lrm: 13.4
// expect: error
// kind: semantic
// error-line: 8
// A function cannot call a task, since a task may block.
module m;
  task t; #1; endtask
  function void f(); t(); endfunction
endmodule
