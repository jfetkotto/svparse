// lrm: 8.18 8.25
// expect: pass
class A #(int N=3); protected typedef logic [N-1:0] word; endclass
class B extends A#(9); endclass
class C #(type P=B) extends P;
  typedef P::word V;
endclass
class D #(type P=B) extends A#(9);
  typedef P::word V;
endclass
module top;
  C#()::V x;
  D#(B)::V y;
  if ($bits(x) != 9 || $bits(y) != 9) $error("wrong base specialization");
endmodule
