// lrm: 16.7 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): after a cycle delay inside a property, a sequence_expr.
module m;
  logic a, b;
  property p; a ##1 @(*) b; endproperty
endmodule
