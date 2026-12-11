// lrm: 16.14.3
// expect: error
// kind: syntax
module m (input logic clk, a);
  cover property (@(posedge clk) a) $display("x"); else $display("y");
endmodule
