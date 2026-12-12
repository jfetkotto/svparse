// lrm: 6.20.3
// expect: pass
module child #(parameter type T = int, parameter type U = T) ();
  T a;
  U b;
  localparam int WA = $bits(a), WB = $bits(b);
  if (WA != 16) $error("T override");
  if (WB != 16) $error("U follows T");
endmodule
module m;
  child #(.T(shortint)) c ();
endmodule
