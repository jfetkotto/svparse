// lrm: 25.9.2 25.9
// expect: pass
// A virtual interface of a modport that lists a clocking block reaches it
// through the modport.
interface bus (input logic clk);
  logic [7:0] data;
  clocking cb @(posedge clk); output data; endclocking
  modport tb (clocking cb);
endinterface
module top;
  logic clk;
  bus b (clk);
  virtual bus.tb vb = b.tb;
  initial vb.cb.data <= 2;
endmodule
