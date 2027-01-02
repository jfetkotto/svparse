// lrm: 20.6.2 8.23 8.25 8.25.1
// expect: pass
class A #(int N=3);
  local typedef logic [N-1:0] word;
  class C #(type P=A#(N));
    typedef P::word V;
  endclass
endclass
module top;
  A#(9)::C#()::V x;
  localparam int W=$bits(x);
  if (W != 9) $error("expected 9 bits, got %0d", W);
endmodule
