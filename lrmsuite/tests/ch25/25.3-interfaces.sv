// lrm: 25.3 25.4
// expect: pass
interface ifc;
  logic a, b;
endinterface
interface ifc2 (input logic clk, input logic rst);
  logic [7:0] data;
  logic valid;
  wire w;
  assign w = valid;
  initial valid = 0;
  always @(posedge clk) valid <= ~valid;
endinterface : ifc2
interface automatic ifc3; endinterface
module m (ifc2 i);
  initial i.data = 1;
endmodule
module top;
  logic clk, rst;
  ifc2 i (clk, rst);
  m u (i);
  ifc j ();
  assign j.a = j.b;
endmodule
