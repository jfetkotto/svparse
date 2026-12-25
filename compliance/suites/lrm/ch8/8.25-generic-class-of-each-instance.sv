// lrm: 8.25 6.20.2
// expect: pass
// "each instance of the scope containing the generic class declaration creates
// a unique generic class": its members have the parameters of that instance.
module s #(int P = 1, int Bits = 0);
  class C #(int i = 0);
    localparam int V = P * 10 + i;
    logic [P + i : 0] v;
  endclass
  C#(1) c;
  if ($bits(c.v) != Bits) $error("v has P + 2 bits");
  if (C#(2)::V != P * 10 + 2) $error("V is that of the instance");
  for (genvar g = 0; g < 2; g++) begin : b
    class D #(int i = 0);
      localparam int V = P * 10 + g + i;
    endclass
    if (D#(3)::V != P * 10 + g + 3) $error("V is that of the block");
  end
endmodule
module m;
  s #(3, 5) a ();
  s #(6, 8) b ();
  s #(.Bits(3)) c ();
endmodule
