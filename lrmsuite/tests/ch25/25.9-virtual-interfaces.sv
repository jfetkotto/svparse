// lrm: 25.9 25.9.1 25.9.2
// expect: pass
interface bus (input logic clk);
  logic [7:0] data;
  clocking cb @(posedge clk); output data; endclocking
  modport tb (clocking cb);
  modport raw (output data);
endinterface
module top;
  logic clk;
  bus b (clk);
  class Driver;
    virtual bus vif;
    virtual bus.tb tvif;
    virtual interface bus ivif;
    function new(virtual bus v); vif = v; endfunction
    task run();
      vif.data = 1;
      @(posedge vif.clk);
      tvif.cb.data <= 2;
    endtask
  endclass
  Driver d;
  initial begin
    d = new(b);
    d.vif = b;
    d.tvif = b;
    d.tvif = d.vif;
    if (d.vif == b) ;
    if (d.vif == null) ;
    d.vif = null;
  end
endmodule
