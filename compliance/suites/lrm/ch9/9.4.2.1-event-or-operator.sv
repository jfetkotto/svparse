// lrm: 9.4.2.1 9.4.2
// expect: pass
// Events joined by or, or by a comma, trigger the control when any one does.
module m;
  logic a, b, c, clk;
  initial begin
    @(a or b or c);
    @(a, b, c);
    @(posedge clk or negedge a, c);
  end
endmodule
