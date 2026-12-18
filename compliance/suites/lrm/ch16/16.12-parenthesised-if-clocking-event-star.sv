// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): in an if inside parentheses.
module m;
  logic a, b, r, c;
  assert property (@(posedge c) a |-> (if (r) @( *) b));
endmodule
