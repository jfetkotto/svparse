// lrm: 16.5 16.14
// expect: pass
module m (input logic clk, a, b);
  assert property (@(posedge clk) a |-> b);
  assume property (@(posedge clk) a);
  cover property (@(posedge clk) a ##1 b);
  restrict property (@(posedge clk) a);
  cover sequence (@(posedge clk) a ##1 b);
  lab: assert property (@(posedge clk) a) else $error("x");
  assert property (@(posedge clk) a) $display("ok"); else $error("x");
  cover property (@(posedge clk) a) $display("hit");
endmodule
