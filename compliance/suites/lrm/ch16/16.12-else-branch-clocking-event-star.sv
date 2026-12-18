// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): in the else branch of a property if, spaced.
module m;
  logic a, b, r, c;
  assert property (@(posedge c) if (r) a else @( *) b);
endmodule
