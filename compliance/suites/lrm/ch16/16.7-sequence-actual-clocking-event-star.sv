// lrm: 16.7 A.6.5
// expect: error
// kind: syntax
// error-line: 9
// A clocking_event has no @* or @(*) form (Annex A.6.5): leading a sequence actual argument.
module m;
  logic a, clk;
  sequence s2(x); x; endsequence
  assert property (s2(@( *) a));
endmodule
