// lrm: 6.5 6.6.1
// expect: pass
// A net may have many continuous drivers; its type resolves them.
module m;
  logic a, b;
  wire w;
  assign w = a;
  assign w = b;
endmodule
