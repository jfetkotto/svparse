// lrm: 16.12.1
// expect: error
// kind: semantic
// error-line: 7
module m (input logic a, b);
  property p(x, y); x |-> y; endproperty
  assert property (p(a));
endmodule
