// lrm: 16.12.8 16.12
// expect: pass
// implies and iff join two properties.
module m (input logic clk, a, b, c);
  assert property (@(posedge clk) (a implies b) and (b iff c));
endmodule
