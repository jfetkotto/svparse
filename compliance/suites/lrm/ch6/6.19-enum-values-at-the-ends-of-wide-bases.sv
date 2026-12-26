// lrm: 6.19
// expect: pass
// Each value fits its base type, and no two of an enum are the same in all the
// bits of it. '1 is -1 in a signed base, so the next value is 0.
module top;
  enum longint {A = '1, B, C = 64'sh7fff_ffff_ffff_ffff, D = 64'sh8000_0000_0000_0000} a;
  enum bit [127:0] {E = '1, F = 64'hffff_ffff_ffff_ffff + 128'h0, G, H = 0} b;
  enum logic [2:0] {I = 'x, J = 'z, K = 3'bx01, L = 3'bz01, M[2] = 6} c;
  if (B != 0) $error("B = %0d", B);
  if (G != 128'h1_0000_0000_0000_0000) $error("G = %h", G);
  if (M1 != 7) $error("M1 = %0d", M1);
endmodule
