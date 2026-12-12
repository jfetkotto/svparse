// lrm: 16.14.3
// expect: error
// kind: syntax
// error-line: 6
module m (input logic clk, a);
  cover property (@(posedge clk) a) $display("x"); else $display("y");
endmodule
