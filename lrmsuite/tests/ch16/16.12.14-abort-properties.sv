// lrm: 16.12.14
// expect: pass
module m (input logic clk, a, b, c);
  property p1; accept_on (c) a; endproperty
  property p2; reject_on (c) a; endproperty
  property p3; sync_accept_on (c) a; endproperty
  property p4; sync_reject_on (c) a; endproperty
  property p5; accept_on (c) a |-> b; endproperty
  property p6; disable iff (c) a |-> b; endproperty
endmodule
