// lrm: 13.3
// expect: error
// kind: semantic
module m;
  int n;
  task t; endtask
  initial n = t();
endmodule
