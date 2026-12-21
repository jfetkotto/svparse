// lrm: 13.3 23.8.1
// expect: error
// kind: semantic
// error-line: 9
// t, found in top above the instance of child (LRM 23.8.1), is a task: it is
// enabled from a statement and has no value to assign.
module child;
  int n;
  initial n = t(1);
endmodule
module top;
  task automatic t(input int a); endtask
  child c ();
endmodule
