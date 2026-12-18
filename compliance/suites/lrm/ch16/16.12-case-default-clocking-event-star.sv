// lrm: 16.12 A.6.5
// expect: error
// kind: syntax
// error-line: 8
// A clocking_event has no @* or @(*) form (Annex A.6.5): in the default of a property case, spaced.
module m;
  logic a, b, r, c;
  assert property (@(posedge c) case (r) 1: a; default: @( *) b; endcase);
endmodule
