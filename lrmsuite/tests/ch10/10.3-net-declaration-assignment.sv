// lrm: 10.3.2
// expect: pass
module m;
  logic a;
  wire w = a;
  wire #3 x = a;
  wire (weak0, weak1) y = a;
endmodule
