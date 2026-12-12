// lrm: A.2.7
// expect: pass
// A task has a lifetime, ANSI or old-style arguments, and an optional end
// label.
module m;
  task t1; endtask
  task t2(); endtask
  task automatic t3(input int a, output int b); b = a; endtask
  task static t4; endtask
  task t5; input int a; output int b; b = a; endtask : t5
endmodule
