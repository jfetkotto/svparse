// lrm: 25.7.4 25.7
// expect: pass
// With extern forkjoin, several instances may export the same task, and a
// call runs all of them.
interface bus;
  extern forkjoin task count(output int n);
  modport slave (export count);
endinterface
module dev #(parameter int ID = 0) (bus.slave b);
  task b.count(output int n); n = ID; endtask
endmodule
module top;
  bus b ();
  dev #(1) d1 (b);
  dev #(2) d2 (b);
endmodule
