// lrm: 14.11
// expect: pass
module m (input logic clk);
  logic a;
  int n;
  clocking cb @(posedge clk); input a; endclocking
  default clocking dc @(posedge clk); endclocking
  initial begin
    ##1;
    ##n;
    ##(n + 1);
    ##2 a = 0;
  end
endmodule
