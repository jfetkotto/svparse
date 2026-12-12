// lrm: 13.3
// expect: error
// kind: semantic
// error-line: 7
// A task returns nothing.
module m;
  task int t(); return 1; endtask
endmodule
