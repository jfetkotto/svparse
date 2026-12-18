// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): antecedent delay and, the event clocks the whole implication (16.13.3).
module m;
  logic a, b, r, c, d, e;
  assert property (@(posedge c) @(*) a ##1 b and c |-> d);
endmodule
