// lrm: 25.5 25.5.1 25.5.2 25.5.3 25.5.4
// expect: pass
interface bus (input logic clk);
  logic [7:0] data;
  logic req, ack;
  modport master (input ack, output req, data, input clk);
  modport slave (output ack, input req, data, input clk);
  modport mon (input data, req, ack);
  modport expr (input .x(data[3:0]), output .y(req));
endinterface
module m (bus.master b);
  initial b.req = 1;
endmodule
module s (bus.slave b);
  initial b.ack = 1;
endmodule
module top;
  logic clk;
  bus b (clk);
  m u1 (b.master);
  s u2 (b);
endmodule
