// lrm: 20.6.2 8.23 8.25
// expect: pass
class B #(type vec=bit [1:0]); endclass
class C extends B#(bit [2:0]); endclass
class D #(type T=C);
  typedef T::vec [3:0] V [2];
endclass
module top;
  D#(C)::V v;
  if ($bits(v) != 24) $error("expected two arrays of four 3-bit vectors");
endmodule
