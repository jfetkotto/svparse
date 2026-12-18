// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): property antecedent followed by nonoverlapped, the event clocks the whole implication (16.13.3).
module m;
  logic a, b, r, c, d, e;
  property p; @(posedge c) @(*) a #=# b ##1 d |=> e; endproperty
endmodule
