// lrm: 16.14.6 16.14.6.1
// expect: pass
module m (input logic clk, a, b);
  always @(posedge clk) begin
    assert property (a |-> b);
    assume property (a);
    cover property (a ##1 b);
    if (a) assert property (b);
  end
  always @(posedge clk) begin
    assert property (@(posedge clk) a);
  end
endmodule
