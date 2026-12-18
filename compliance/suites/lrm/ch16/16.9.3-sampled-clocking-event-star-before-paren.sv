// lrm: 16.9.3 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): @* directly before the closing parenthesis.
module m;
  logic a, clk;
  assert property (@(posedge clk) $rose(a, @*));
endmodule
