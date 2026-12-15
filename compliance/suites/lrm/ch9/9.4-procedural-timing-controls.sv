// lrm: 9.4
// expect: pass
module m;
  logic clk, a, b;
  event e;
  initial begin
    #5 a = 1;
    @(posedge clk) a = 0;
    @e b = 1;
    wait (a == 0) b = 0;
    a = #3 1;
  end
endmodule
