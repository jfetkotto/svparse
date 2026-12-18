// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): after always [m:n].
module m;
  logic a, b, r, c;
  assert property (@(posedge c) always [1:2] @(*) b);
endmodule
