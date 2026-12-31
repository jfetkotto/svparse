// lrm: 11.3.1 11.8.2
// expect: pass
module m;
  localparam shortreal S = 1.0;
  localparam C = S + 16777217;
  if ($bits(C) != 32 || C != 16777216.0) $error("addition");
  localparam D = 16777217 - S;
  if ($bits(D) != 32 || D != 16777215.0) $error("subtraction");
  localparam M = S * 16777217;
  if ($bits(M) != 32 || M != 16777216.0) $error("multiplication");
  localparam Q = S / 3;
  if ($bits(Q) != 32 || Q != 0.3333333432674408) $error("division");
  localparam P = 16777217 ** S;
  if ($bits(P) != 32 || P != 16777216.0) $error("power");
endmodule
