// lrm: 14.3 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): unspaced, in a clocking declaration.
module m;
  logic a, clk;
  clocking cb @(*); input a; endclocking
endmodule
