// lrm: 14.9
// expect: pass
interface bus (input logic clk);
  logic req, gnt;
  clocking cb @(posedge clk);
    input gnt;
    output req;
  endclocking
  modport mp (clocking cb);
  modport tb (input clk, clocking cb);
endinterface
module m (bus.mp i);
  initial begin i.cb.req <= 1; @(i.cb); end
endmodule
module top;
  logic clk;
  bus b (clk);
  m u (b);
endmodule
