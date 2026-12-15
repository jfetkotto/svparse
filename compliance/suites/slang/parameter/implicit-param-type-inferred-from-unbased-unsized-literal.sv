
module sub #(P = 0, parameter signed Q = 0) ();
  if (P > 2) $error("Unexpected value for P: %d", P);
  if ($bits(P) != 1) $error("Unexpected width for P");
  if ($bits(Q) != 1 || Q != -1) $error("Unexpected value for Q");
endmodule

module top;
  sub #('1, '1) u_sub ();
endmodule
