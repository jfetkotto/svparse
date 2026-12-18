// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): an event after a clocking event in a property, spaced.
module m;
  logic a, b, r, c, d;
  property p; @(posedge c) @( *) a; endproperty
endmodule
