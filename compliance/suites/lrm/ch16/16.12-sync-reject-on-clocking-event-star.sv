// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): after sync_reject_on (...), spaced.
module m;
  logic a, b, r, c;
  assert property (@(posedge c) sync_reject_on (r) @( *) b);
endmodule
