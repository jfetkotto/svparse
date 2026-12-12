// lrm: 9.4.5
// expect: pass
module m;
  logic clk, a, b;
  initial begin
    a = #5 b;
    a <= #5 b;
    a = @(posedge clk) b;
    a <= @(posedge clk) b;
    a = repeat (3) @(posedge clk) b;
    a <= repeat (2) @(posedge clk) b;
  end
endmodule
