// lrm: 25.9.1 25.9
// expect: pass
// A clocking block of an interface is reached through a virtual interface.
interface bus (input logic clk);
  logic [7:0] data;
  clocking cb @(posedge clk); output data; endclocking
endinterface
module top;
  logic clk;
  bus b (clk);
  virtual bus vb = b;
  initial begin
    @(vb.cb);
    vb.cb.data <= 1;
  end
endmodule
