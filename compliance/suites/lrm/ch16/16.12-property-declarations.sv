// lrm: 16.12 16.12.1
// expect: pass
module m (input logic clk, a, b, c);
  default clocking dc @(posedge clk); endclocking
  property p0; a |-> b; endproperty
  property p1(x, y); @(posedge clk) x |-> y; endproperty
  property p2(property q); not q; endproperty
  property p3(sequence s, untyped x); s |-> x; endproperty
  property p4; @(posedge clk) disable iff (c) a |=> b; endproperty
  property p5(logic x = 1'b1); x; endproperty
  property p6; p1(a, b); endproperty : p6
  assert property (p1(a, b));
  assert property (p0);
  assert property (@(posedge clk) p2(a ##1 b));
endmodule
