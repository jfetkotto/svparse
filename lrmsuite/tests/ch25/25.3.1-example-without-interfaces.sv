// lrm: 25.3.1
// expect: pass
module memory (input logic clk, input logic [7:0] addr, input logic we, inout wire [7:0] data);
endmodule
module top;
  logic clk, we;
  logic [7:0] addr;
  wire [7:0] data;
  memory m (clk, addr, we, data);
endmodule
