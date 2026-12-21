// lrm: 13.4 23.8.1
// expect: error
// kind: semantic
// error-line: 8
// A function cannot call a task, here one found in top above the instance of
// child (LRM 23.8.1), since a task may block.
module child;
  function automatic int f(); t(); return 0; endfunction
  int n;
  initial n = f();
endmodule
module top;
  task automatic t(); #1; endtask
  child c ();
endmodule
