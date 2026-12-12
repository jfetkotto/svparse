// lrm: 9.2.2.1
// expect: pass
module m;
  logic clk, a, b;
  always #5 clk = ~clk;
  always @(posedge clk) a <= b;
  always @(a or b) b = a;
  always @(a, b) b = a;
  always @* b = a;
  always @(*) b = a;
endmodule
