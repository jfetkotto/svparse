// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): cover property event followed by spaced, the event clocks the whole property (16.13.3).
module m;
  logic a, b, r, c, d;
  cover property (@(posedge c) @( *) a #=# b);
endmodule
