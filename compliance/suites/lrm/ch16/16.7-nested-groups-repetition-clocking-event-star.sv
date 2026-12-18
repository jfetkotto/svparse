// lrm: 16.7 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): groups in groups before a repetition, spaced.
module m;
  logic a, b, r, c, d;
  assert property (@(posedge c) ((((@( *) a))) [*2]));
endmodule
