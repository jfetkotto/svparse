// lrm: 20.12
// expect: pass
module m (input logic clk, a);
  always @(posedge clk) begin
    if ($rose(a)) ;
    if ($fell(a)) ;
    if ($stable(a)) ;
    if ($changed(a)) ;
    if ($past(a)) ;
    if ($sampled(a)) ;
  end
endmodule
