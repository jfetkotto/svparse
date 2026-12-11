// lrm: 16.12.1
// expect: error
// kind: semantic
module m (input logic a, b);
  property p(x, y); x |-> y; endproperty
  assert property (p(a));
endmodule
