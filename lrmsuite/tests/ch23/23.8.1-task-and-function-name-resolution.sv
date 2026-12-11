// lrm: 23.8.1
// expect: pass
module sub; initial top.t(); endmodule
module top;
  task t; endtask
  sub u ();
endmodule
