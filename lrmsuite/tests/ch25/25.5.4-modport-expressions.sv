// lrm: 25.5.4 25.5
// expect: pass
// A modport expression gives a port its own name for an expression of the
// interface, such as a part-select.
interface bus (input logic clk);
  logic [7:0] data;
  logic req, ack;
  modport low (input .lo(data[3:0]), output .done(ack));
endinterface
module dev (bus.low b);
  assign b.done = b.lo[0];
endmodule
module top;
  logic clk;
  bus b (clk);
  dev d (b.low);
endmodule
