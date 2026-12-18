// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): after accept_on (...).
module m;
  logic a, b, r, c;
  assert property (@(posedge c) accept_on (r) @(*) b);
endmodule
