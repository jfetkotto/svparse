// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): antecedent intersect s until with, the event leads a property_expr (16.13.3).
module m;
  logic a, b, c, d;
  assert property (@(posedge c) @( *) a intersect b s_until_with d);
endmodule
