// lrm: 16.7 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): event after event group implication, a sequence_expr.
module m;
  logic a, b, r, c, d;
  assert property (@(posedge c) (@(posedge c) @(*) a) |-> b);
endmodule
