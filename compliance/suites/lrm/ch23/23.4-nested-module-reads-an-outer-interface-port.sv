// lrm: 23.4 25.3
// expect: pass
// The interface behind a port of the outer module is that of its instance.
interface bus #(parameter int W = 1) ();
  logic [W-1:0] d;
  typedef logic [W-1:0] word;
endinterface
module outer #(parameter int M = 1) (bus p);
  module inner;
    typedef p.word word;
    if ($bits(p.d) + M != 5) $error("a signal of the interface");
    if ($bits(word) + M != 5) $error("a type of the interface");
  endmodule
  inner u ();
endmodule
module top;
  bus #(2) x ();
  bus #(3) y ();
  outer #(3) a (x);
  outer #(2) b (y);
endmodule
