// lrm: 14.16.2 14.16
// expect: pass
// A drive of a clocking output may be delayed by ## cycles, and a ## before
// the statement waits before driving.
module m (input logic clk);
  logic a;
  clocking cb @(posedge clk);
    output a;
  endclocking
  default clocking cb;
  initial begin
    cb.a <= ##2 1;
    ##1 cb.a <= 0;
  end
endmodule
