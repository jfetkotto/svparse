// lrm: 8.25 8.13
// expect: pass
// "class D3 #(type P = real) extends C #(P); // T is P": the members of the base
// are part of the subclass (8.13), with what the extends clause gives them.
module m;
  class C #(type T = bit, int n = 1);
    typedef T X;
    localparam int V = n + 100;
    T v;
  endclass
  class D3 #(type P = real, int k = 0) extends C#(P, k + 1);
    localparam int L = V;
  endclass
  class E extends C#(byte, 9);
  endclass
  D3#(logic [23:0], 4) d;
  E e;
  if ($bits(D3#(logic [23:0])::X) != 24) $error("X is P");
  if ($bits(d.v) != 24) $error("v is a P");
  if (D3#(logic [23:0], 4)::V != 105) $error("V is 105");
  if (D3#(logic [23:0], 4)::L != 105) $error("L is 105");
  if (E::V != 109) $error("V is 109 in E");
  if ($bits(e.v) != 8) $error("v is a byte in E");
endmodule
