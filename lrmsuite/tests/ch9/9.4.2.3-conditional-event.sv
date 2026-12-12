// lrm: 9.4.2.3
// expect: pass
module m;
  logic clk, en, a;
  initial begin
    @(posedge clk iff en);
    @(a iff en == 1);
    @(posedge clk iff en or negedge clk);
  end
endmodule
