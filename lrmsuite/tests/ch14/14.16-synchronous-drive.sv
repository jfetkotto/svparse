// lrm: 14.16 14.16.1 14.16.2
// expect: pass
module m (input logic clk);
  logic a, b;
  clocking cb @(posedge clk);
    output a;
    inout b;
  endclocking
  default clocking cb;
  initial begin
    cb.a <= 1;
    cb.a <= ##2 1;
    cb.a <= ##1 cb.b;
    cb.b <= 0;
    ##1 cb.a <= 1;
  end
endmodule
