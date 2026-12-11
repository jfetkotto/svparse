// lrm: 16.12.2 16.12.3 16.12.4 16.12.5 16.12.6 16.12.7 16.12.8
// expect: pass
module m (input logic clk, a, b, c);
  property p1; a ##1 b; endproperty
  property p2; not (a ##1 b); endproperty
  property p3; (a ##1 b) or (b ##1 a); endproperty
  property p4; (a ##1 b) and (b ##1 a); endproperty
  property p5; if (a) b else c; endproperty
  property p6; if (a) b; endproperty
  property p7; a |-> b; endproperty
  property p8; a |=> b; endproperty
  property p9; a #-# b; endproperty
  property p10; a #=# b; endproperty
  property p11; a implies b; endproperty
  property p12; a iff b; endproperty
  property p13; (a ##1 b) |-> c; endproperty
endmodule
