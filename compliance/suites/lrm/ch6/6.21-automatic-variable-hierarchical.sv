// lrm: 6.21
// expect: error
// kind: semantic
// error-line: 8
// An automatic variable cannot be named hierarchically.
module m;
  task automatic t; int count = 0; endtask
  initial $display(t.count);
endmodule
