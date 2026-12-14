// lrm: 16.12.13
// expect: error
// kind: semantic
// error-line: 7
// The weak eventually operator needs a bounded range.
module m (input logic a);
  property p; eventually a; endproperty
endmodule
