// lrm: 16.4
// expect: error
// kind: syntax
module m;
  logic a;
  initial assert #1 (a);
endmodule
