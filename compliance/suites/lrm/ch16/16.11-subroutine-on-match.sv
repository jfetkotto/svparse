// lrm: 16.11
// expect: pass
module m (input logic clk, a, b);
  sequence s; a ##1 b; endsequence
  sequence s1; (a ##1 b, $display("match")); endsequence
  sequence s2; (a, $display("a")) ##1 (b, $display("b")); endsequence
  sequence s3; (a, $error("x"), $display("y")); endsequence
endmodule
