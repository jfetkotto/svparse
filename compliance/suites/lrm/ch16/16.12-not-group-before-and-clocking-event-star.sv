// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): a group after not, before and.
module m;
  logic a, b, r, c, d;
  assert property (@(posedge c) not (@(*) a) and b);
endmodule
