// lrm: 16.7 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): event after event intersect no implication, the event leads a sequence_expr.
module m;
  logic a, b, r, c, d, e;
  assert property (@(posedge c) @( *) a intersect b);
endmodule
