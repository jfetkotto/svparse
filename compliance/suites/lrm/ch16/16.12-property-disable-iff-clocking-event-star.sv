// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): after disable iff in a property declaration, spaced.
module m;
  logic a, b, r, c;
  property p; disable iff (r) @( *) a; endproperty
endmodule
