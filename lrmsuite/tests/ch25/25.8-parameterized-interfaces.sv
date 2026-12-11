// lrm: 25.8
// expect: pass
interface bus #(parameter int W = 8, parameter type T = logic) (input logic clk);
  T [W-1:0] data;
endinterface
module m (bus b);
endmodule
module top;
  logic clk;
  bus #(16) b16 (clk);
  bus #(.W(4), .T(bit)) b4 (clk);
  bus b8 (clk);
  m u (b16);
endmodule
