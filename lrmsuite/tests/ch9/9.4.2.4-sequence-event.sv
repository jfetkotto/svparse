// lrm: 9.4.2.4
// expect: pass
module m;
  logic clk, a, b;
  sequence s; @(posedge clk) a ##1 b; endsequence
  initial begin
    @(s);
    @s;
    wait (s.triggered);
  end
endmodule
