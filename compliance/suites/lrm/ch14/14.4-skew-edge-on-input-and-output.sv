// lrm: 14.4
// expect: pass
module m (input logic clk);
  logic a, b;
  clocking cb @(posedge clk);
    input negedge a;
    output edge b;
  endclocking
endmodule
