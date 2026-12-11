// lrm: 16.12.11
// expect: pass
module m (input logic a);
  property p; always [1:$] a; endproperty
endmodule
