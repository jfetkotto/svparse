// lrm: 23.3.3.6
// expect: error
// kind: semantic
module m;
  uwire w;
  logic a, b;
  assign w = a;
  assign w = b;
endmodule
