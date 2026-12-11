// lrm: 6.10 10.3
// expect: pass
// The left side of a continuous assignment declares a 1-bit wire if the name
// is not declared.
module m;
  logic a;
  assign w = a;
  assign y = w;
endmodule
