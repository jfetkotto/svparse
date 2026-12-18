// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): spaced, leading a sequence.
module m;
  logic a, clk;
  sequence s; @( *) a; endsequence
endmodule
