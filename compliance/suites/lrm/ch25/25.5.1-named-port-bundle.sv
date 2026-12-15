// lrm: 25.5.1 25.5
// expect: pass
// A module port names an interface and modport, and the instance connects
// the interface.
interface bus (input logic clk);
  logic [7:0] data;
  logic req, ack;
  modport target (input req, data, output ack);
endinterface
module dev (bus.target b);
  assign b.ack = b.req;
endmodule
module top;
  logic clk;
  bus b (clk);
  dev d (b);
endmodule
