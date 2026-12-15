// lrm: 3.6
// expect: pass
// A checker encapsulates assertions and is instantiated like a module.
checker req_ack (logic clk, req, ack);
  a1: assert property (@(posedge clk) req |=> ack);
endchecker
module m (input logic clk, req, ack);
  req_ack c (clk, req, ack);
endmodule
