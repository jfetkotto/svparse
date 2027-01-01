// lrm: 20.6.2 8.23 8.13 8.25
// expect: pass
class B #(int N=4);
  typedef logic [N-1:0] vec;
endclass
class C extends B#(8); endclass
class D #(type T=C);
  typedef T::vec V;
endclass
module top;
  D#(C)::V v;
  localparam int W = $bits(v);
  if (W != 8) $error("inherited width %d", W);
  if ($bits(D#(B#(13))::V) != 13) $error("direct width");
  if ($bits(D#()::V) != 8) $error("default width");
endmodule
