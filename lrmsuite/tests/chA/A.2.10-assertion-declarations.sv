// lrm: A.2.10 A.6.10
// expect: pass
module m (input logic clk, a, b, c);
  default clocking @(posedge clk); endclocking
  property p1; a |-> b; endproperty
  property p2(x, y); x |=> y; endproperty : p2
  property p3(property q); q; endproperty
  sequence s1; a ##1 b; endsequence
  sequence s2(sequence s, untyped u); s ##1 u; endsequence
  assert property (p1);
  assert property (p2(a, b)) else $error("x");
  assume property (@(posedge clk) a);
  cover property (p1) $display("c");
  cover sequence (s1);
  restrict property (@(posedge clk) a);
  let l(x) = x;
endmodule
