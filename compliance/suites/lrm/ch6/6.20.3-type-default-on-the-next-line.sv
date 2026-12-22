// lrm: 6.20.3 5.3
// expect: pass
// A newline is white space (5.3), so a type parameter's default may stand on the
// line after its "=", alone or in a list, with signing and packed dimensions.
class c #(type P =
    int unsigned);
  localparam type Q =
    shortint unsigned;
  P p;
  Q q;
endclass
module m;
  localparam type T =
    logic [7:0];
  parameter type U =
    int unsigned;
  localparam type V = bit, W =
    bit signed [1:0] [3:0], X =
    byte;
  T t;
  U u;
  V v;
  W w;
  X x;
  c #(int) h;
  if ($bits(t) != 8) $error("T");
  if ($bits(u) != 32) $error("U");
  if ($bits(v) != 1) $error("V");
  if ($bits(w) != 8) $error("W");
  if ($bits(x) != 8) $error("X");
  if ($bits(c#(int)::Q) != 16) $error("Q");
endmodule
