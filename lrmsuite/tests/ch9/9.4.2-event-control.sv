// lrm: 9.4.2 9.4.2.1 9.4.2.2
// expect: pass
module m;
  logic clk, b, c;
  logic [1:0] a;
  event e;
  initial begin
    @(posedge clk);
    @(negedge clk);
    @(edge clk);
    @(a or b or c);
    @(a, b, c);
    @(posedge clk or negedge a);
    @a;
    @(e);
    @e;
    @*;
    @(*);
    @(a[0]);
    @(a == b);
    @(posedge a or posedge b, c);
  end
endmodule
