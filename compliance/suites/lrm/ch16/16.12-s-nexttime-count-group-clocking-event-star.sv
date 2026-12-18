// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): a group after s_nexttime [n], before or.
module m;
  logic a, b, r, c, d;
  assert property (@(posedge c) s_nexttime [2] (@(*) a) or b);
endmodule
