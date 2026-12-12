// lrm: 25.5.5
// expect: pass
interface bus (input logic clk);
  logic a, b;
  clocking cb @(posedge clk); input a; output b; endclocking
  modport tb (clocking cb, input clk);
  modport dut (input b, output a);
endinterface
