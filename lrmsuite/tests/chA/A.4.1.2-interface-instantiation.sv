// lrm: A.4.1.2
// expect: pass
// An interface instance is written like a module instance.
interface ifc #(parameter int W = 1) (input logic clk); endinterface
module top;
  logic clk;
  ifc i1 (clk);
  ifc #(.W(4)) i2 (.clk);
  ifc i3 [1:0] (clk);
endmodule
