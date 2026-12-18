// lrm: 9.4.2.2 9.4.2
// expect: pass
// @* and @(*) are sensitive to every variable the statement reads.
module m;
  logic a, b, y, z;
  always @* y = a & b;
  always @(*) z = a | b;
  // White space between the tokens of @(*) is allowed (Annex A.6.5).
  always @( *) y = a;
  always @(* ) z = b;
  always @( * ) y = b;
endmodule
