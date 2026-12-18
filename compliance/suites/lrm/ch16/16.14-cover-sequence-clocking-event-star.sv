// lrm: 16.14 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): a cover sequence leading event.
module m;
  logic a, clk;
  cover sequence (@( *) a);
endmodule
