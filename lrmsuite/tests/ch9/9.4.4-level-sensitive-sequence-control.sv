// lrm: 9.4.4
// expect: pass
module m;
  logic clk, a, b;
  sequence s;
    @(posedge clk) a ##1 b;
  endsequence
  initial begin
    wait (s.triggered);
    $display("matched");
  end
endmodule
