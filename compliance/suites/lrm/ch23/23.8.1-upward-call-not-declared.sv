// lrm: 23.8.1
// expect: error
// kind: semantic
// error-line: 9
// No scope around the call and no module above child declares a task or
// function poke.
module child;
  int n;
  initial poke(n);
endmodule
module top;
  task automatic peek(input int v); endtask
  child c ();
endmodule
