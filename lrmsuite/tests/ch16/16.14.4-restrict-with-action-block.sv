// lrm: 16.14.4
// expect: error
// kind: syntax
// error-line: 7
// A restrict statement has no action block.
module m (input logic clk, a);
  restrict property (@(posedge clk) a) $display("x");
endmodule
