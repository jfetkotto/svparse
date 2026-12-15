// lrm: 13.3.2 10.4.2
// expect: error
// kind: semantic
// error-line: 10
// A variable of an automatic task is freed when the task returns, so it
// shall not be the target of a nonblocking assignment.
module m;
  task automatic t;
    int x;
    x <= 1;
  endtask
endmodule
