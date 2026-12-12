// lrm: 13.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  int n;
  task t; endtask
  initial n = t();
endmodule
