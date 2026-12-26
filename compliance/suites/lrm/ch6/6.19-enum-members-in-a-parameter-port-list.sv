// lrm: 6.19 6.20.1 23.9
// expect: pass
// The names of an enum written in a parameter port list are constants of the
// module, whatever the parameter: of its type, or in its default value.
module m #(parameter enum {A = 3, B} p = B, int w = $bits(enum logic [6:0] {C = 5, D}),
           int q = B + D) ();
  localparam int x = B, y = D;
  int v;
  assign v = A + C;
  if (x != 4) $error("B = %0d", x);
  if (y != 6) $error("D = %0d", y);
  if (p != 4) $error("p = %0d", p);
  if (w != 7) $error("w = %0d", w);
  if (q != 10) $error("q = %0d", q);
endmodule
module top;
  m u ();
endmodule
