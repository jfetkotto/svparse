// lrm: 14.8
// expect: pass
module m;
  logic clk1, clk2, a, b;
  clocking cb1 @(posedge clk1); input a; endclocking
  clocking cb2 @(negedge clk2); output b; endclocking
  initial begin
    @(cb1);
    cb2.b <= cb1.a;
  end
endmodule
