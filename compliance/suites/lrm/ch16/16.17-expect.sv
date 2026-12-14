// lrm: 16.17
// expect: pass
module m (input logic clk, a, b);
  default clocking cb @(posedge clk); endclocking
  initial begin
    expect (@(posedge clk) a ##1 b);
    expect (@(posedge clk) a ##1 b) $display("pass");
    expect (@(posedge clk) a ##1 b) else $display("fail");
    expect (@(posedge clk) a ##1 b) $display("pass"); else $display("fail");
    expect (a ##1 b);
  end
endmodule
