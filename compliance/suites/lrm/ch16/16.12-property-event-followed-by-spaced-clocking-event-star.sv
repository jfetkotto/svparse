// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): property event followed by spaced, the event clocks the whole property (16.13.3).
module m;
  logic a, b, r, c, d;
  property p; @(posedge c) @( *) a #=# b; endproperty
endmodule
