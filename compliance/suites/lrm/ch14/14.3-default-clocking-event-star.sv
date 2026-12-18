// lrm: 14.3 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): spaced, in a default clocking declaration.
module m;
  logic a, clk;
  default clocking @( *); endclocking
endmodule
