// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): group event after event implication and, the event clocks the whole property (16.13.3).
module m;
  logic a, b, r, c, d;
  assert property ((@(posedge c) @(*) a |-> b) and d);
endmodule
