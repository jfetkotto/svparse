// lrm: 6.19 23.9
// expect: pass
// Each module is a scope, so its header may use names another one uses.
module a (input enum {OFF, ON} p);
  localparam int x = ON;
  if (x != 1) $error("a.ON = %0d", x);
endmodule
module b (input enum {ON = 5, OFF} p);
  localparam int x = ON;
  if (x != 5) $error("b.ON = %0d", x);
endmodule
module top;
  a u1 (.p());
  b u2 (.p());
endmodule
