// lrm: 11.6.3
// expect: pass
module m;
  logic [3:0] a = 4'hF, b = 4'h1;
  logic [4:0] sum1, sum2;
  initial begin
    sum1 = a + b;
    sum2 = {1'b0, a} + b;
    if (sum1 !== 5'd0 && sum1 !== 5'd16) $error("context");
    if (sum2 !== 5'd16) $error("self");
  end
endmodule
