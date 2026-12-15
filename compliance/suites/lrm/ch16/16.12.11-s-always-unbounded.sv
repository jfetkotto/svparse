// lrm: 16.12.11
// expect: error
// kind: semantic
// error-line: 7
// The strong always operator needs a bounded range.
module m (input logic a);
  property p; s_always [1:$] a; endproperty
endmodule
