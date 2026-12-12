// lrm: 16.14.2
// expect: error
// kind: syntax
module m;
  logic clk, a;
  a1: assume property (@(posedge clk) a) else $error("x") else $error("y");
endmodule
