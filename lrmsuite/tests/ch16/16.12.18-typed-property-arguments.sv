// lrm: 16.12.18 16.12.19
// expect: pass
module m (input logic clk, a, b);
  property p1(logic x, bit [3:0] y, int z); x; endproperty
  property p2(local input logic x); x; endproperty
  property p3(sequence s); s; endproperty
  property p4(property q); q; endproperty
  property p5(event e, logic x); @(e) x; endproperty
  property p6(untyped u); u; endproperty
  property p7(string s); a; endproperty
endmodule
