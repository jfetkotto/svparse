// lrm: 9.4.5
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a, b;
  initial a = repeat (2) b;
endmodule
