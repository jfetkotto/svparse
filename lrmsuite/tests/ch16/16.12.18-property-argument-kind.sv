// lrm: 16.12.18
// expect: error
// kind: semantic
// error-line: 8
// A sequence cannot be passed where a typed (logic) argument is wanted.
module m (input logic a, b);
  property p(logic x); x; endproperty
  assert property (p(a ##1 b));
endmodule
