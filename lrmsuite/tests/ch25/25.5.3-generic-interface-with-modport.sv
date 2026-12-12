// lrm: 25.5.3 25.5
// expect: pass
// A generic interface port takes its modport from the connection.
interface bus (input logic clk);
  logic [7:0] data;
  logic req, ack;
  modport target (input req, data, output ack);
endinterface
module dev (interface b);
  assign b.ack = b.req;
endmodule
module top;
  logic clk;
  bus b (clk);
  dev d (b.target);
endmodule
