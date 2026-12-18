// lrm: 6.20.1
// expect: pass
module child #(int N = 1, M = 2, type T = int, U = shortint, localparam type V = byte, W = T) ();
  T a;
  U b;
  V c;
  W d;
  localparam int WA = $bits(a), WB = $bits(b), WC = $bits(c), WD = $bits(d);
  if (WA != 32) $error("T default");
  if (WB != 16) $error("U default");
  if (WC != 8) $error("V default");
  if (WD != 32) $error("W follows T");
  if (N + M != 3) $error("value parameters");
endmodule
module m;
  child #(1, 2, int, shortint) c ();
  child #(.U(shortint)) c2 ();
endmodule
