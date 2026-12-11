// lrm: 16.14.5
// expect: pass
// The assertion statement can name a property by hierarchy.
module sub (input logic clk, a);
  property p; @(posedge clk) a; endproperty
endmodule
module m (input logic clk, a);
  sub u (clk, a);
  assert property (u.p);
endmodule
