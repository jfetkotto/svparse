// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): an event after a clocking event in an assertion.
module m;
  logic a, b, r, c, d;
  assert property (@(posedge c) @(*) a);
endmodule
