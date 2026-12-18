// lrm: 16.7 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): an or operand inside strong, in a property declaration.
module m;
  logic a, b, r, c, d;
  property p; strong(a or @(*) b); endproperty
endmodule
