// lrm: 10.3.1 10.3
// expect: pass
// A net declaration may carry an assignment, with a delay or strength, that
// acts as a continuous assignment to the net.
module m;
  logic a;
  wire w = a;
  wire #3 x = a;
  wire (weak0, weak1) y = a;
endmodule
