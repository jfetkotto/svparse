// lrm: 16.12.20
// expect: pass
module m;
  logic clk, req, ack, rst;
  property p; @(posedge clk) disable iff (rst) req |-> ##[1:4] ack; endproperty
  a1: assert property (p);
endmodule
