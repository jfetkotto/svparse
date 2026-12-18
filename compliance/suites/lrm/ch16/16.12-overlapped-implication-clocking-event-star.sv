// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): after |->, a property_expr.
module m;
  logic a, b, r, c;
  assert property (@(posedge c) a |-> @(*) b);
endmodule
