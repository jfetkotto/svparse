// lrm: 16.12.10 16.12.11 16.12.12 16.12.13 16.12.15
// expect: pass
module m (input logic clk, a, b);
  property p1; nexttime a; endproperty
  property p2; nexttime [2] a; endproperty
  property p3; s_nexttime a; endproperty
  property p4; s_nexttime [2] a; endproperty
  property p5; always a; endproperty
  property p6; always [1:3] a; endproperty
  property p7; s_always [1:3] a; endproperty
  property p8; a until b; endproperty
  property p9; a s_until b; endproperty
  property p10; a until_with b; endproperty
  property p11; a s_until_with b; endproperty
  property p12; eventually [1:3] a; endproperty
  property p13; s_eventually a; endproperty
  property p14; s_eventually [1:3] a; endproperty
  property p15; strong (a ##1 b); endproperty
  property p16; weak (a ##1 b); endproperty
endmodule
