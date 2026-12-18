// lrm: 19.3 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): unspaced, as the coverage_event of a covergroup.
module m;
  logic a, clk;
  covergroup cg @(*); coverpoint a; endgroup
endmodule
