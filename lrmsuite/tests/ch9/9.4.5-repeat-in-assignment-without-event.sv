// lrm: 9.4.5
// expect: error
// kind: syntax
module m;
  logic a, b;
  initial a = repeat (2) b;
endmodule
