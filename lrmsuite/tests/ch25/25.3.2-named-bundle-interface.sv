// lrm: 25.3.2
// expect: pass
interface bus (input logic clk);
  logic [7:0] addr, data;
  logic we;
endinterface
module memory (bus b); endmodule
module top;
  logic clk;
  bus b (clk);
  memory m (b);
endmodule
